package main

import (
	"context"
	"net/http"
	"os"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/auth"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/config"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/db"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/events"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/httpx"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
)

func main() {
	log := logger.New("driver-service", config.EnvString("LOG_LEVEL", "info"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://driver_user:driver_pass@localhost:5432/driver_db?sslmode=disable"))
	if err != nil {
		log.Error("db_connect_failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "./migrations"); err != nil {
		log.Error("migrations_failed", "err", err)
		os.Exit(1)
	}

	nc, err := nats.Connect(config.EnvString("NATS_URL", "nats://localhost:4222"))
	if err == nil {
		defer nc.Close()
		if js, err := events.EnsureStream(ctx, nc); err == nil {
			events.StartOutboxRelay(ctx, pool, js, log)
		}
	}

	verifier := auth.NewJWKSVerifier(config.EnvString("JWKS_URL", "http://localhost:8081/.well-known/jwks.json"))
	authMW := auth.Middleware(verifier)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "driver-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// Submit driver application & vehicle
	mux.Handle("POST /api/v1/drivers/applications", authMW(auth.RequirePermission("driver.application:submit", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			FullName        string `json:"full_name"`
			PhoneE164       string `json:"phone_e164"`
			ServiceTypeCode string `json:"service_type_code"`
			Make            string `json:"make"`
			Model           string `json:"model"`
			ModelYear       int    `json:"model_year"`
			Color           string `json:"color"`
			PlateNumber     string `json:"plate_number"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.FullName == "" || req.PlateNumber == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "full_name and plate_number required")
			return
		}
		if req.ServiceTypeCode == "" {
			req.ServiceTypeCode = "standard"
		}

		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		driverID := id.NewV7()
		_, err = tx.Exec(r.Context(), `
			INSERT INTO driver_profiles (id, account_id, full_name, phone_e164, onboarding_status)
			VALUES ($1, $2, $3, $4, 'PENDING')
			ON CONFLICT (account_id) DO UPDATE SET full_name = EXCLUDED.full_name, updated_at = NOW()
		`, driverID, claims.Subject, req.FullName, req.PhoneE164)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "profile upsert failed")
			return
		}
		_ = tx.QueryRow(r.Context(), `SELECT id FROM driver_profiles WHERE account_id = $1`, claims.Subject).Scan(&driverID)

		appID := id.NewV7()
		_, err = tx.Exec(r.Context(), `INSERT INTO driver_applications (id, driver_id, status) VALUES ($1, $2, 'SUBMITTED')`, appID, driverID)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "application failed")
			return
		}

		vehicleID := id.NewV7()
		_, err = tx.Exec(r.Context(), `
			INSERT INTO vehicles (id, driver_id, service_type_code, make, model, model_year, color, plate_number)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (plate_number) DO UPDATE SET make = EXCLUDED.make, model = EXCLUDED.model
		`, vehicleID, driverID, req.ServiceTypeCode, req.Make, req.Model, req.ModelYear, req.Color, req.PlateNumber)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "vehicle insert failed")
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}

		httpx.WriteJSON(w, http.StatusCreated, map[string]any{
			"driver_id":      driverID.String(),
			"application_id": appID.String(),
			"status":         "SUBMITTED",
		})
	})))

	// Get current driver profile + active vehicle
	mux.Handle("GET /api/v1/drivers/me", authMW(auth.RequirePermission("driver.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		row := getDriverByAccount(r.Context(), pool, claims.Subject)
		if row == nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "driver profile not found")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, row)
	})))

	// Lookup driver summary by account_id (used by ride-service & passenger UI via gateway)
	mux.Handle("GET /api/v1/drivers/by-account/{accountId}", authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accountID := r.PathValue("accountId")
		row := getDriverByAccount(r.Context(), pool, accountID)
		if row == nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "driver not found")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, row)
	})))

	// Toggle availability
	mux.Handle("POST /api/v1/drivers/me/availability", authMW(auth.RequirePermission("driver.availability:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			AvailabilityStatus string `json:"availability_status"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || (req.AvailabilityStatus != "ONLINE_AVAILABLE" && req.AvailabilityStatus != "OFFLINE") {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "availability_status must be ONLINE_AVAILABLE or OFFLINE")
			return
		}

		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		var driverID, onboarding, prevAvail string
		err = tx.QueryRow(r.Context(), `
			SELECT id, onboarding_status, availability_status
			FROM driver_profiles WHERE account_id = $1 FOR UPDATE
		`, claims.Subject).Scan(&driverID, &onboarding, &prevAvail)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "driver profile not found")
			return
		}
		if onboarding != "APPROVED" {
			httpx.WriteError(w, http.StatusForbidden, "driver_not_approved", "driver must be APPROVED before going online")
			return
		}

		_, _ = tx.Exec(r.Context(), `UPDATE driver_profiles SET availability_status = $1, updated_at = NOW() WHERE id = $2`, req.AvailabilityStatus, driverID)
		_, _ = tx.Exec(r.Context(), `INSERT INTO driver_status_history (id, driver_id, from_status, to_status) VALUES ($1, $2, $3, $4)`, id.NewV7(), driverID, prevAvail, req.AvailabilityStatus)
		_ = events.EnqueueOutbox(r.Context(), tx, "driver-service", "driver.availability.changed.v1", httpx.RequestIDFromContext(r.Context()), map[string]any{
			"driver_account_id":   claims.Subject,
			"availability_status": req.AvailabilityStatus,
		})
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"availability_status": req.AvailabilityStatus})
	})))

	// List applications for onboarding agents
	mux.Handle("GET /api/v1/drivers/applications", authMW(auth.RequirePermission("driver.onboarding:review", func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `
			SELECT da.id, dp.id, dp.account_id, dp.full_name, dp.phone_e164, dp.onboarding_status, da.status, da.submitted_at
			FROM driver_applications da
			JOIN driver_profiles dp ON dp.id = da.driver_id
			ORDER BY da.submitted_at DESC
			LIMIT 50
		`)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var appID, drvID, accID, name, phone, onb, st string
			var subAt any
			if err := rows.Scan(&appID, &drvID, &accID, &name, &phone, &onb, &st, &subAt); err == nil {
				list = append(list, map[string]any{
					"application_id":    appID,
					"driver_id":         drvID,
					"account_id":        accID,
					"full_name":         name,
					"phone_e164":        phone,
					"onboarding_status": onb,
					"status":            st,
					"submitted_at":      subAt,
				})
			}
		}
		if list == nil {
			list = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"applications": list})
	})))

	// Approve or reject driver application
	mux.Handle("POST /api/v1/drivers/applications/{id}/decision", authMW(auth.RequirePermission("driver.onboarding:approve", func(w http.ResponseWriter, r *http.Request) {
		appID := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Decision string `json:"decision"`
			Notes    string `json:"notes"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || (req.Decision != "APPROVED" && req.Decision != "REJECTED") {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "decision must be APPROVED or REJECTED")
			return
		}

		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		var driverID, accountID string
		err = tx.QueryRow(r.Context(), `
			SELECT dp.id, dp.account_id
			FROM driver_applications da
			JOIN driver_profiles dp ON dp.id = da.driver_id
			WHERE da.id = $1 FOR UPDATE
		`, appID).Scan(&driverID, &accountID)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "application not found")
			return
		}

		_, _ = tx.Exec(r.Context(), `UPDATE driver_applications SET status = $1 WHERE id = $2`, req.Decision, appID)
		_, _ = tx.Exec(r.Context(), `UPDATE driver_profiles SET onboarding_status = $1, updated_at = NOW() WHERE id = $2`, req.Decision, driverID)
		_, _ = tx.Exec(r.Context(), `
			INSERT INTO driver_approvals (id, application_id, reviewer_account_id, decision, notes)
			VALUES ($1, $2, $3, $4, $5)
		`, id.NewV7(), appID, claims.Subject, req.Decision, req.Notes)

		if req.Decision == "APPROVED" {
			_ = events.EnqueueOutbox(r.Context(), tx, "driver-service", "driver.approved.v1", httpx.RequestIDFromContext(r.Context()), map[string]any{
				"driver_id":  driverID,
				"account_id": accountID,
			})
		}
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"decision": req.Decision, "driver_id": driverID})
	})))

	mux.Handle("GET /api/v1/drivers/me/payout-destinations", authMW(auth.RequirePermission("driver.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		rows, err := pool.Query(r.Context(), `
			SELECT pd.id, pd.provider, pd.account_mask, pd.is_verified
			FROM payout_destinations pd
			JOIN driver_profiles dp ON dp.id = pd.driver_id
			WHERE dp.account_id = $1
			ORDER BY pd.created_at DESC
		`, claims.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var pid, prov, mask string
			var ver bool
			if err := rows.Scan(&pid, &prov, &mask, &ver); err == nil {
				list = append(list, map[string]any{"id": pid, "provider": prov, "account_mask": mask, "is_verified": ver})
			}
		}
		if list == nil {
			list = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"payout_destinations": list})
	})))

	mux.Handle("POST /api/v1/drivers/me/payout-destinations", authMW(auth.RequirePermission("driver.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Provider    string `json:"provider"`
			AccountMask string `json:"account_mask"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Provider == "" || req.AccountMask == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "provider and account_mask required")
			return
		}
		var driverID string
		if err := pool.QueryRow(r.Context(), `SELECT id FROM driver_profiles WHERE account_id = $1`, claims.Subject).Scan(&driverID); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "driver profile not found")
			return
		}
		pid := id.NewV7()
		_, err := pool.Exec(r.Context(), `
			INSERT INTO payout_destinations (id, driver_id, provider, account_mask, is_verified)
			VALUES ($1, $2, $3, $4, TRUE)
		`, pid, driverID, req.Provider, req.AccountMask)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "insert failed")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": pid.String()})
	})))

	mux.Handle("GET /api/v1/drivers/me/stats", authMW(auth.RequirePermission("driver.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var rating, accRate float64
		var totalRides int
		var onb, avail string
		err := pool.QueryRow(r.Context(), `
			SELECT rating_avg, total_rides, acceptance_rate, onboarding_status, availability_status
			FROM driver_profiles WHERE account_id = $1
		`, claims.Subject).Scan(&rating, &totalRides, &accRate, &onb, &avail)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "driver profile not found")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"rating_avg":          rating,
			"total_rides":         totalRides,
			"acceptance_rate":     accRate,
			"onboarding_status":   onb,
			"availability_status": avail,
		})
	})))

	port := config.EnvString("PORT", "8083")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}

func getDriverByAccount(ctx context.Context, pool *pgxpool.Pool, accountID string) map[string]any {
	var id, fullName, phone, onb, avail string
	var rating float64
	var totalRides int
	err := pool.QueryRow(ctx, `
		SELECT id, full_name, phone_e164, onboarding_status, availability_status, rating_avg, total_rides
		FROM driver_profiles WHERE account_id = $1
	`, accountID).Scan(&id, &fullName, &phone, &onb, &avail, &rating, &totalRides)
	if err != nil {
		return nil
	}
	res := map[string]any{
		"id":                  id,
		"account_id":          accountID,
		"full_name":           fullName,
		"phone_e164":          phone,
		"onboarding_status":   onb,
		"availability_status": avail,
		"rating_avg":          rating,
		"total_rides":         totalRides,
	}
	var vMake, vModel, vColor, vPlate, vType string
	var vYear int
	err = pool.QueryRow(ctx, `
		SELECT service_type_code, make, model, model_year, color, plate_number
		FROM vehicles WHERE driver_id = $1 AND is_active = TRUE LIMIT 1
	`, id).Scan(&vType, &vMake, &vModel, &vYear, &vColor, &vPlate)
	if err == nil {
		res["vehicle"] = map[string]any{
			"service_type_code": vType,
			"make":              vMake,
			"model":             vModel,
			"model_year":        vYear,
			"color":             vColor,
			"plate_number":      vPlate,
		}
	}
	return res
}
