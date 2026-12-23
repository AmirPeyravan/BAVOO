package main

import (
	"context"
	"net/http"
	"os"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/auth"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/config"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/db"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/httpx"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/logger"
	"github.com/jackc/pgx/v5"
)

func main() {
	log := logger.New("passenger-service", config.EnvString("LOG_LEVEL", "info"))
	ctx := context.Background()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://passenger_user:passenger_pass@localhost:5432/passenger_db?sslmode=disable"))
	if err != nil {
		log.Error("db_connect_failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "./migrations"); err != nil {
		log.Error("migrations_failed", "err", err)
		os.Exit(1)
	}

	verifier := auth.NewJWKSVerifier(config.EnvString("JWKS_URL", "http://localhost:8081/.well-known/jwks.json"))
	authMW := auth.Middleware(verifier)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "passenger-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// Get or auto-create passenger profile
	mux.Handle("GET /api/v1/passengers/me", authMW(auth.RequirePermission("passenger.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var pID, fullName, email, defaultPM string
		err := pool.QueryRow(r.Context(), `
			SELECT id, full_name, email, default_payment_method
			FROM passenger_profiles WHERE account_id = $1
		`, claims.Subject).Scan(&pID, &fullName, &email, &defaultPM)
		if err == pgx.ErrNoRows {
			newID := id.NewV7()
			pID = newID.String()
			fullName = "Bavoo Passenger"
			defaultPM = "WALLET"
			_, err = pool.Exec(r.Context(), `
				INSERT INTO passenger_profiles (id, account_id, full_name, default_payment_method)
				VALUES ($1, $2, $3, $4)
			`, newID, claims.Subject, fullName, defaultPM)
			if err != nil {
				httpx.WriteError(w, http.StatusInternalServerError, "db_error", "failed to create profile")
				return
			}
			_, _ = pool.Exec(r.Context(), `INSERT INTO passenger_preferences (passenger_id) VALUES ($1) ON CONFLICT DO NOTHING`, newID)
		} else if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "failed to load profile")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"id":                     pID,
			"account_id":             claims.Subject,
			"full_name":              fullName,
			"email":                  email,
			"default_payment_method": defaultPM,
		})
	})))

	mux.Handle("PUT /api/v1/passengers/me", authMW(auth.RequirePermission("passenger.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			FullName             string `json:"full_name"`
			Email                string `json:"email"`
			DefaultPaymentMethod string `json:"default_payment_method"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
			return
		}
		if req.DefaultPaymentMethod == "" {
			req.DefaultPaymentMethod = "WALLET"
		}
		_, err := pool.Exec(r.Context(), `
			INSERT INTO passenger_profiles (id, account_id, full_name, email, default_payment_method)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (account_id) DO UPDATE
			SET full_name = EXCLUDED.full_name,
			    email = EXCLUDED.email,
			    default_payment_method = EXCLUDED.default_payment_method,
			    updated_at = NOW()
		`, id.NewV7(), claims.Subject, req.FullName, req.Email, req.DefaultPaymentMethod)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "failed to update profile")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"updated": true})
	})))

	mux.Handle("GET /api/v1/passengers/me/saved-places", authMW(auth.RequirePermission("passenger.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		rows, err := pool.Query(r.Context(), `
			SELECT sp.id, sp.label, sp.address, sp.latitude, sp.longitude
			FROM saved_places sp
			JOIN passenger_profiles pp ON pp.id = sp.passenger_id
			WHERE pp.account_id = $1
			ORDER BY sp.created_at DESC
		`, claims.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var places []map[string]any
		for rows.Next() {
			var pid, label, addr string
			var lat, lng float64
			if err := rows.Scan(&pid, &label, &addr, &lat, &lng); err == nil {
				places = append(places, map[string]any{"id": pid, "label": label, "address": addr, "latitude": lat, "longitude": lng})
			}
		}
		if places == nil {
			places = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"saved_places": places})
	})))

	mux.Handle("POST /api/v1/passengers/me/saved-places", authMW(auth.RequirePermission("passenger.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Label     string  `json:"label"`
			Address   string  `json:"address"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Label == "" || req.Address == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "label and address required")
			return
		}
		var passengerID string
		if err := pool.QueryRow(r.Context(), `SELECT id FROM passenger_profiles WHERE account_id = $1`, claims.Subject).Scan(&passengerID); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "profile_not_found", "passenger profile not found")
			return
		}
		placeID := id.NewV7()
		_, err := pool.Exec(r.Context(), `
			INSERT INTO saved_places (id, passenger_id, label, address, latitude, longitude)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, placeID, passengerID, req.Label, req.Address, req.Latitude, req.Longitude)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "insert failed")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": placeID.String()})
	})))

	port := config.EnvString("PORT", "8082")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}
