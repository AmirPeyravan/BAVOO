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
	"github.com/bavoo/bavoo/services/passenger-service/internal/domain"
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

	mux.Handle("GET /api/v1/passengers/me/preferences", authMW(auth.RequirePermission("passenger.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var music, temp string
		var luggage, wheelchair, animal bool
		err := pool.QueryRow(r.Context(), `
			SELECT pr.music_preference, pr.temperature_preference, pr.luggage_help, pr.wheelchair_accessible, pr.service_animal
			FROM passenger_preferences pr
			JOIN passenger_profiles pp ON pp.id = pr.passenger_id
			WHERE pp.account_id = $1
		`, claims.Subject).Scan(&music, &temp, &luggage, &wheelchair, &animal)
		if err != nil {
			httpx.WriteJSON(w, http.StatusOK, map[string]any{
				"music_preference": "no_preference", "temperature_preference": "no_preference",
				"luggage_help": false, "wheelchair_accessible": false, "service_animal": false,
			})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"music_preference": music, "temperature_preference": temp,
			"luggage_help": luggage, "wheelchair_accessible": wheelchair, "service_animal": animal,
		})
	})))

	mux.Handle("PUT /api/v1/passengers/me/preferences", authMW(auth.RequirePermission("passenger.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			MusicPreference       string `json:"music_preference"`
			TemperaturePreference string `json:"temperature_preference"`
			LuggageHelp           bool   `json:"luggage_help"`
			WheelchairAccessible  bool   `json:"wheelchair_accessible"`
			ServiceAnimal         bool   `json:"service_animal"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid JSON")
			return
		}
		var passengerID string
		if err := pool.QueryRow(r.Context(), `SELECT id FROM passenger_profiles WHERE account_id = $1`, claims.Subject).Scan(&passengerID); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "passenger profile not found")
			return
		}
		_, err := pool.Exec(r.Context(), `
			INSERT INTO passenger_preferences (passenger_id, music_preference, temperature_preference, luggage_help, wheelchair_accessible, service_animal)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (passenger_id) DO UPDATE SET
				music_preference = EXCLUDED.music_preference,
				temperature_preference = EXCLUDED.temperature_preference,
				luggage_help = EXCLUDED.luggage_help,
				wheelchair_accessible = EXCLUDED.wheelchair_accessible,
				service_animal = EXCLUDED.service_animal,
				updated_at = NOW()
		`, passengerID, req.MusicPreference, req.TemperaturePreference, req.LuggageHelp, req.WheelchairAccessible, req.ServiceAnimal)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "update failed")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"updated": true})
	})))

	mux.Handle("GET /api/v1/passengers/me/emergency-contacts", authMW(auth.RequirePermission("passenger.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		rows, err := pool.Query(r.Context(), `
			SELECT ec.id, ec.name, ec.phone_e164, ec.relationship
			FROM emergency_contacts ec
			JOIN passenger_profiles pp ON pp.id = ec.passenger_id
			WHERE pp.account_id = $1
			ORDER BY ec.created_at DESC
		`, claims.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var contacts []map[string]any
		for rows.Next() {
			var cid, name, phone, rel string
			if err := rows.Scan(&cid, &name, &phone, &rel); err == nil {
				contacts = append(contacts, map[string]any{"id": cid, "name": name, "phone_e164": phone, "relationship": rel})
			}
		}
		if contacts == nil {
			contacts = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"emergency_contacts": contacts})
	})))

	mux.Handle("POST /api/v1/passengers/me/emergency-contacts", authMW(auth.RequirePermission("passenger.profile:manage_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Name         string `json:"name"`
			PhoneE164    string `json:"phone_e164"`
			Relationship string `json:"relationship"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Name == "" || !domain.ValidateContactPhone(req.PhoneE164) {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "name and valid E.164 phone_e164 required")
			return
		}
		if req.Relationship == "" {
			req.Relationship = "trusted_contact"
		}
		var passengerID string
		if err := pool.QueryRow(r.Context(), `SELECT id FROM passenger_profiles WHERE account_id = $1`, claims.Subject).Scan(&passengerID); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "passenger profile not found")
			return
		}
		cid := id.NewV7()
		_, err := pool.Exec(r.Context(), `
			INSERT INTO emergency_contacts (id, passenger_id, name, phone_e164, relationship)
			VALUES ($1, $2, $3, $4, $5)
		`, cid, passengerID, req.Name, req.PhoneE164, req.Relationship)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "insert failed")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": cid.String()})
	})))

	port := config.EnvString("PORT", "8082")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}
