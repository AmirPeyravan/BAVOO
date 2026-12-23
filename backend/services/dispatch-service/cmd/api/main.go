package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/auth"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/config"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/db"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/events"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/httpx"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	log := logger.New("dispatch-service", config.EnvString("LOG_LEVEL", "info"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://dispatch_user:dispatch_pass@localhost:5432/dispatch_db?sslmode=disable"))
	if err != nil {
		log.Error("db_connect_failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "./migrations"); err != nil {
		log.Error("migrations_failed", "err", err)
		os.Exit(1)
	}

	locationURL := config.EnvString("LOCATION_URL", "http://localhost:8086")
	httpClient := &http.Client{Timeout: 4 * time.Second}

	nc, err := nats.Connect(config.EnvString("NATS_URL", "nats://localhost:4222"))
	if err == nil {
		defer nc.Close()
		if js, err := events.EnsureStream(ctx, nc); err == nil {
			events.StartOutboxRelay(ctx, pool, js, log)
			startRideRequestedConsumer(ctx, js, pool, httpClient, locationURL, log)
		}
	}

	verifier := auth.NewJWKSVerifier(config.EnvString("JWKS_URL", "http://localhost:8081/.well-known/jwks.json"))
	authMW := auth.Middleware(verifier)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "dispatch-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// List pending offers for driver
	mux.Handle("GET /api/v1/dispatch/offers/me", authMW(auth.RequirePermission("dispatch.offer:respond_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		rows, err := pool.Query(r.Context(), `
			SELECT o.id, o.ride_id, o.estimated_fare_minor, o.currency, o.expires_at,
			       j.service_type_code, j.pickup_address, j.dropoff_address, j.pickup_lat, j.pickup_lng, j.dropoff_lat, j.dropoff_lng
			FROM driver_offers o
			JOIN dispatch_jobs j ON j.id = o.dispatch_job_id
			WHERE o.driver_account_id = $1 AND o.status = 'PENDING' AND o.expires_at > NOW() AND j.status = 'SEARCHING'
			ORDER BY o.created_at DESC
		`, claims.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var offers []map[string]any
		for rows.Next() {
			var oid, rid, cur, svc, pAddr, dAddr string
			var fare int64
			var exp time.Time
			var pLat, pLng, dLat, dLng float64
			if err := rows.Scan(&oid, &rid, &fare, &cur, &exp, &svc, &pAddr, &dAddr, &pLat, &pLng, &dLat, &dLng); err == nil {
				offers = append(offers, map[string]any{
					"id":                   oid,
					"ride_id":              rid,
					"estimated_fare_minor": fare,
					"currency":             cur,
					"expires_at":           exp,
					"service_type_code":    svc,
					"pickup_address":       pAddr,
					"dropoff_address":      dAddr,
					"pickup_lat":           pLat,
					"pickup_lng":           pLng,
					"dropoff_lat":          dLat,
					"dropoff_lng":          dLng,
				})
			}
		}
		if offers == nil {
			offers = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"offers": offers})
	})))

	// Accept offer atomically
	mux.Handle("POST /api/v1/dispatch/offers/{id}/accept", authMW(auth.RequirePermission("dispatch.offer:respond_own", func(w http.ResponseWriter, r *http.Request) {
		offerID := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())

		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		var jobID, rideID, drvAccID, offerStatus, jobStatus string
		var expiresAt time.Time
		err = tx.QueryRow(r.Context(), `
			SELECT o.dispatch_job_id, o.ride_id, o.driver_account_id, o.status, o.expires_at, j.status
			FROM driver_offers o
			JOIN dispatch_jobs j ON j.id = o.dispatch_job_id
			WHERE o.id = $1
			FOR UPDATE OF j, o
		`, offerID).Scan(&jobID, &rideID, &drvAccID, &offerStatus, &expiresAt, &jobStatus)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "offer not found")
			return
		}
		if drvAccID != claims.Subject {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "offer belongs to another driver")
			return
		}
		if offerStatus != "PENDING" || jobStatus != "SEARCHING" || time.Now().UTC().After(expiresAt) {
			httpx.WriteError(w, http.StatusConflict, "offer_unavailable", "offer expired or ride already assigned")
			return
		}

		_, _ = tx.Exec(r.Context(), `UPDATE driver_offers SET status = 'ACCEPTED', responded_at = NOW() WHERE id = $1`, offerID)
		_, _ = tx.Exec(r.Context(), `UPDATE driver_offers SET status = 'SUPERSEDED' WHERE dispatch_job_id = $1 AND id <> $2 AND status = 'PENDING'`, jobID, offerID)
		_, _ = tx.Exec(r.Context(), `UPDATE dispatch_jobs SET status = 'ASSIGNED', updated_at = NOW() WHERE id = $1`, jobID)

		_ = events.EnqueueOutbox(r.Context(), tx, "dispatch-service", "dispatch.offer.accepted.v1", httpx.RequestIDFromContext(r.Context()), map[string]any{
			"offer_id":          offerID,
			"ride_id":           rideID,
			"driver_account_id": claims.Subject,
			"accepted_at":       time.Now().UTC(),
		})
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"accepted": true, "ride_id": rideID})
	})))

	// Reject offer
	mux.Handle("POST /api/v1/dispatch/offers/{id}/reject", authMW(auth.RequirePermission("dispatch.offer:respond_own", func(w http.ResponseWriter, r *http.Request) {
		offerID := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		_, _ = pool.Exec(r.Context(), `
			UPDATE driver_offers SET status = 'REJECTED', responded_at = NOW()
			WHERE id = $1 AND driver_account_id = $2 AND status = 'PENDING'
		`, offerID, claims.Subject)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"rejected": true})
	})))

	port := config.EnvString("PORT", "8085")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}

func startRideRequestedConsumer(ctx context.Context, js jetstream.JetStream, pool *pgxpool.Pool, client *http.Client, locationURL string, log interface{ Warn(string, ...any); Info(string, ...any) }) {
	cons, err := js.CreateOrUpdateConsumer(ctx, "BAVOO_EVENTS", jetstream.ConsumerConfig{
		Durable:       "dispatch_service_ride_requested",
		FilterSubject: "bavoo.events.ride.requested.v1",
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		log.Warn("dispatch_consumer_failed", "err", err)
		return
	}
	_, _ = cons.Consume(func(msg jetstream.Msg) {
		var env events.Envelope
		if err := json.Unmarshal(msg.Data(), &env); err != nil {
			_ = msg.Ack()
			return
		}
		var p struct {
			RideID            string  `json:"ride_id"`
			ServiceTypeCode   string  `json:"service_type_code"`
			QuotedAmountMinor int64   `json:"quoted_amount_minor"`
			Currency          string  `json:"currency"`
			PickupLat         float64 `json:"pickup_lat"`
			PickupLng         float64 `json:"pickup_lng"`
			PickupAddress     string  `json:"pickup_address"`
			DropoffLat        float64 `json:"dropoff_lat"`
			DropoffLng        float64 `json:"dropoff_lng"`
			DropoffAddress    string  `json:"dropoff_address"`
		}
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			_ = msg.Ack()
			return
		}

		nearby := findNearbyDrivers(ctx, client, locationURL, p.PickupLat, p.PickupLng)

		tx, err := pool.Begin(ctx)
		if err != nil {
			return
		}
		defer tx.Rollback(ctx)
		tag, err := tx.Exec(ctx, `INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING`, env.EventID)
		if err != nil || tag.RowsAffected() == 0 {
			_ = msg.Ack()
			return
		}

		jobID := id.NewV7()
		_, _ = tx.Exec(ctx, `
			INSERT INTO dispatch_jobs (id, ride_id, service_type_code, status, current_attempt, pickup_lat, pickup_lng, pickup_address, dropoff_lat, dropoff_lng, dropoff_address, estimated_fare_minor, currency)
			VALUES ($1, $2, $3, 'SEARCHING', 1, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (ride_id) DO NOTHING
		`, jobID, p.RideID, p.ServiceTypeCode, p.PickupLat, p.PickupLng, p.PickupAddress, p.DropoffLat, p.DropoffLng, p.DropoffAddress, p.QuotedAmountMinor, p.Currency)

		notified := 0
		exp := time.Now().UTC().Add(2 * time.Minute)
		for _, drvAccID := range nearby {
			offerID := id.NewV7()
			_, _ = tx.Exec(ctx, `
				INSERT INTO driver_offers (id, dispatch_job_id, ride_id, driver_account_id, status, estimated_fare_minor, currency, expires_at)
				VALUES ($1, $2, $3, $4, 'PENDING', $5, $6, $7)
			`, offerID, jobID, p.RideID, drvAccID, p.QuotedAmountMinor, p.Currency, exp)
			_ = events.EnqueueOutbox(ctx, tx, "dispatch-service", "dispatch.offer.created.v1", env.CorrelationID, map[string]any{
				"offer_id":          offerID.String(),
				"ride_id":           p.RideID,
				"driver_account_id": drvAccID,
				"expires_at":        exp,
			})
			notified++
		}
		_, _ = tx.Exec(ctx, `INSERT INTO dispatch_attempts (id, dispatch_job_id, attempt_no, drivers_notified) VALUES ($1, $2, 1, $3)`, id.NewV7(), jobID, notified)

		if err := tx.Commit(ctx); err == nil {
			_ = msg.Ack()
		}
	})
}

func findNearbyDrivers(ctx context.Context, client *http.Client, locationURL string, lat, lng float64) []string {
	url := fmt.Sprintf("%s/api/v1/locations/drivers/nearby?lat=%f&lng=%f&radius_km=25", locationURL, lat, lng)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return nil
	}
	defer resp.Body.Close()
	var out struct {
		Drivers []struct {
			DriverAccountID string `json:"driver_account_id"`
		} `json:"drivers"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	var ids []string
	for _, d := range out.Drivers {
		ids = append(ids, d.DriverAccountID)
	}
	return ids
}
