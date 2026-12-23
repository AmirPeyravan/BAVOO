package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/auth"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/config"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/db"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/httpx"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/logger"
	"github.com/bavoo/bavoo/services/pricing-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log := logger.New("pricing-service", config.EnvString("LOG_LEVEL", "info"))
	ctx := context.Background()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://pricing_user:pricing_pass@localhost:5432/pricing_db?sslmode=disable"))
	if err != nil {
		log.Error("db_connect_failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "./migrations"); err != nil {
		log.Error("migrations_failed", "err", err)
		os.Exit(1)
	}
	_ = seedPricing(ctx, pool)

	locationURL := config.EnvString("LOCATION_URL", "http://localhost:8086")
	httpClient := &http.Client{Timeout: 4 * time.Second}
	verifier := auth.NewJWKSVerifier(config.EnvString("JWKS_URL", "http://localhost:8081/.well-known/jwks.json"))
	authMW := auth.Middleware(verifier)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "pricing-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// List active service types
	mux.HandleFunc("GET /api/v1/pricing/service-types", func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `
			SELECT st.code, st.display_name, st.description, st.max_passengers,
			       fr.currency, fr.base_fare_minor, fr.per_km_minor, fr.minimum_fare_minor
			FROM service_types st
			JOIN fare_rules fr ON fr.service_type_id = st.id AND fr.is_active = TRUE
			WHERE st.is_active = TRUE
			ORDER BY fr.base_fare_minor ASC
		`)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var code, name, desc, cur string
			var maxPax int
			var base, perKm, minFare int64
			if err := rows.Scan(&code, &name, &desc, &maxPax, &cur, &base, &perKm, &minFare); err == nil {
				list = append(list, map[string]any{
					"code":               code,
					"display_name":       name,
					"description":        desc,
					"max_passengers":     maxPax,
					"currency":           cur,
					"base_fare_minor":    base,
					"per_km_minor":       perKm,
					"minimum_fare_minor": minFare,
				})
			}
		}
		if list == nil {
			list = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"service_types": list})
	})

	// Create reproducible fare quote
	mux.Handle("POST /api/v1/pricing/quotes", authMW(auth.RequirePermission("pricing:quote", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			ServiceTypeCode string  `json:"service_type_code"`
			PickupLat       float64 `json:"pickup_lat"`
			PickupLng       float64 `json:"pickup_lng"`
			DropoffLat      float64 `json:"dropoff_lat"`
			DropoffLng      float64 `json:"dropoff_lng"`
			PromoCode       string  `json:"promo_code"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.ServiceTypeCode == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "service_type_code and coordinates required")
			return
		}

		var rule domain.FareRule
		err := pool.QueryRow(r.Context(), `
			SELECT fr.currency, fr.base_fare_minor, fr.per_km_minor, fr.per_min_minor, fr.minimum_fare_minor, fr.service_fee_minor
			FROM fare_rules fr
			JOIN service_types st ON st.id = fr.service_type_id
			WHERE st.code = $1 AND st.is_active = TRUE AND fr.is_active = TRUE
			LIMIT 1
		`, req.ServiceTypeCode).Scan(&rule.Currency, &rule.BaseFareMinor, &rule.PerKmMinor, &rule.PerMinMinor, &rule.MinimumFareMinor, &rule.ServiceFeeMinor)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "service_type_not_found", "unknown service type")
			return
		}

		distMeters, durSeconds := fetchRouteEstimate(r.Context(), httpClient, locationURL, req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
		totalMinor, items := domain.CalculateFare(rule, distMeters, durSeconds)
		if req.PromoCode != "" {
			var dType string
			var dVal int64
			err := pool.QueryRow(r.Context(), `
				SELECT discount_type, discount_value FROM promo_codes
				WHERE UPPER(code) = UPPER($1) AND valid_until > NOW()
			`, req.PromoCode).Scan(&dType, &dVal)
			if err == nil {
				var disc int64
				totalMinor, disc = domain.ApplyPromo(totalMinor, dType, dVal)
				if disc > 0 {
					items = append(items, domain.QuoteItem{
						Code:        "PROMO_" + req.PromoCode,
						Label:       "Promo discount (" + req.PromoCode + ")",
						AmountMinor: -disc,
					})
				}
			}
		}

		snapshotBytes, _ := json.Marshal(rule)
		quoteID := id.NewV7()
		expiresAt := time.Now().UTC().Add(10 * time.Minute)

		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		_, err = tx.Exec(r.Context(), `
			INSERT INTO fare_quotes (id, passenger_account_id, service_type_code, distance_meters, duration_seconds, total_amount_minor, currency, pricing_snapshot, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, quoteID, claims.Subject, req.ServiceTypeCode, distMeters, durSeconds, totalMinor, rule.Currency, snapshotBytes, expiresAt)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "quote insert failed")
			return
		}
		for _, it := range items {
			_, _ = tx.Exec(r.Context(), `
				INSERT INTO fare_quote_items (id, fare_quote_id, item_code, label, amount_minor)
				VALUES ($1, $2, $3, $4, $5)
			`, id.NewV7(), quoteID, it.Code, it.Label, it.AmountMinor)
		}
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}

		httpx.WriteJSON(w, http.StatusCreated, map[string]any{
			"id":                 quoteID.String(),
			"service_type_code":  req.ServiceTypeCode,
			"distance_meters":    distMeters,
			"duration_seconds":   durSeconds,
			"total_amount_minor": totalMinor,
			"currency":           rule.Currency,
			"items":              items,
			"expires_at":         expiresAt,
		})
	})))

	// Get quote by ID (used by ride-service)
	mux.HandleFunc("GET /api/v1/pricing/quotes/{id}", func(w http.ResponseWriter, r *http.Request) {
		qid := r.PathValue("id")
		var paxID, svcCode, cur string
		var dist, dur int
		var total int64
		var exp time.Time
		err := pool.QueryRow(r.Context(), `
			SELECT passenger_account_id, service_type_code, distance_meters, duration_seconds, total_amount_minor, currency, expires_at
			FROM fare_quotes WHERE id = $1
		`, qid).Scan(&paxID, &svcCode, &dist, &dur, &total, &cur, &exp)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "quote_not_found", "fare quote not found")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"id":                   qid,
			"passenger_account_id": paxID,
			"service_type_code":    svcCode,
			"distance_meters":      dist,
			"duration_seconds":     dur,
			"total_amount_minor":   total,
			"currency":             cur,
			"expires_at":           exp,
		})
	})

	port := config.EnvString("PORT", "8087")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}

func fetchRouteEstimate(ctx context.Context, client *http.Client, baseURL string, lat1, lng1, lat2, lng2 float64) (int, int) {
	body, _ := json.Marshal(map[string]float64{
		"pickup_lat": lat1, "pickup_lng": lng1, "dropoff_lat": lat2, "dropoff_lng": lng2,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/v1/locations/route-estimate", bytes.NewReader(body))
	if err != nil {
		return 3200, 420
	}
	resp, err := client.Do(req)
	if err != nil {
		return 3200, 420
	}
	defer resp.Body.Close()
	var out struct {
		DistanceMeters  int `json:"distance_meters"`
		DurationSeconds int `json:"duration_seconds"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || out.DistanceMeters == 0 {
		return 3200, 420
	}
	return out.DistanceMeters, out.DurationSeconds
}

func seedPricing(ctx context.Context, pool *pgxpool.Pool) error {
	var cnt int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM service_types`).Scan(&cnt); err != nil || cnt > 0 {
		return err
	}
	types := []struct {
		code, name, desc string
		maxPax           int
		base, km, mn, minF, fee int64
	}{
		{"eco", "Bavoo Eco", "Fuel-efficient everyday rides", 4, 250, 120, 25, 600, 75},
		{"standard", "Bavoo Taxi", "Reliable standard city taxi", 4, 300, 150, 30, 700, 100},
		{"comfort", "Bavoo Comfort", "Newer sedans with extra legroom", 4, 450, 210, 40, 1000, 150},
		{"xl", "Bavoo XL", "Spacious SUVs & vans for groups", 6, 600, 270, 50, 1400, 200},
	}
	for _, t := range types {
		stID := id.NewV7()
		_, _ = pool.Exec(ctx, `
			INSERT INTO service_types (id, code, display_name, description, max_passengers)
			VALUES ($1, $2, $3, $4, $5)
		`, stID, t.code, t.name, t.desc, t.maxPax)
		_, _ = pool.Exec(ctx, `
			INSERT INTO fare_rules (id, service_type_id, currency, base_fare_minor, per_km_minor, per_min_minor, minimum_fare_minor, service_fee_minor)
			VALUES ($1, $2, 'USD', $3, $4, $5, $6, $7)
		`, id.NewV7(), stID, t.base, t.km, t.mn, t.minF, t.fee)
	}
	_, _ = pool.Exec(ctx, `
		INSERT INTO promo_codes (id, code, discount_type, discount_value, valid_until)
		VALUES ($1, 'BAVOO20', 'PERCENT', 20, NOW() + INTERVAL '365 days')
		ON CONFLICT (code) DO NOTHING
	`, id.NewV7())
	return nil
}
