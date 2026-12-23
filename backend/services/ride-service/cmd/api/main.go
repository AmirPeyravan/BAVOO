package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/auth"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/config"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/db"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/events"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/httpx"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/logger"
	"github.com/bavoo/bavoo/services/ride-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	log := logger.New("ride-service", config.EnvString("LOG_LEVEL", "info"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://ride_user:ride_pass@localhost:5432/ride_db?sslmode=disable"))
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
			startOfferAcceptedConsumer(ctx, js, pool, log)
			startPaymentSucceededConsumer(ctx, js, pool, log)
		}
	}

	pricingURL := config.EnvString("PRICING_URL", "http://localhost:8087")
	httpClient := &http.Client{Timeout: 4 * time.Second}
	verifier := auth.NewJWKSVerifier(config.EnvString("JWKS_URL", "http://localhost:8081/.well-known/jwks.json"))
	authMW := auth.Middleware(verifier)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "ride-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// Request a ride
	mux.Handle("POST /api/v1/rides", authMW(auth.RequirePermission("ride:request", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			FareQuoteID    string  `json:"fare_quote_id"`
			PaymentMethod  string  `json:"payment_method"`
			PickupLat      float64 `json:"pickup_lat"`
			PickupLng      float64 `json:"pickup_lng"`
			PickupAddress  string  `json:"pickup_address"`
			DropoffLat     float64 `json:"dropoff_lat"`
			DropoffLng     float64 `json:"dropoff_lng"`
			DropoffAddress string  `json:"dropoff_address"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.FareQuoteID == "" || req.PickupAddress == "" || req.DropoffAddress == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "fare_quote_id, pickup_address, and dropoff_address required")
			return
		}
		if req.PaymentMethod == "" {
			req.PaymentMethod = "WALLET"
		}

		quote, err := fetchQuote(r.Context(), httpClient, pricingURL, req.FareQuoteID)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_quote", "fare quote not found or unavailable")
			return
		}
		if quote.PassengerAccountID != claims.Subject {
			httpx.WriteError(w, http.StatusForbidden, "quote_mismatch", "fare quote belongs to another account")
			return
		}
		if time.Now().UTC().After(quote.ExpiresAt) {
			httpx.WriteError(w, http.StatusBadRequest, "quote_expired", "fare quote has expired")
			return
		}

		rideID := id.NewV7()
		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		_, err = tx.Exec(r.Context(), `
			INSERT INTO rides (
				id, passenger_account_id, fare_quote_id, service_type_code, status,
				payment_status, payment_method, quoted_amount_minor, currency,
				pickup_lat, pickup_lng, pickup_address, dropoff_lat, dropoff_lng, dropoff_address
			) VALUES ($1,$2,$3,$4,$5,'PENDING',$6,$7,$8,$9,$10,$11,$12,$13,$14)
		`, rideID, claims.Subject, req.FareQuoteID, quote.ServiceTypeCode, domain.StatusSearching,
			req.PaymentMethod, quote.TotalAmountMinor, quote.Currency,
			req.PickupLat, req.PickupLng, req.PickupAddress, req.DropoffLat, req.DropoffLng, req.DropoffAddress)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "failed to create ride")
			return
		}

		_, _ = tx.Exec(r.Context(), `
			INSERT INTO ride_status_history (id, ride_id, from_status, to_status, actor_account_id, actor_role, reason)
			VALUES ($1, $2, 'NONE', $3, $4, 'passenger', 'ride requested'),
			       ($5, $2, $3, $6, $4, 'system', 'dispatch started')
		`, id.NewV7(), rideID, domain.StatusRequested, claims.Subject, id.NewV7(), domain.StatusSearching)

		_ = events.EnqueueOutbox(r.Context(), tx, "ride-service", "ride.requested.v1", httpx.RequestIDFromContext(r.Context()), map[string]any{
			"ride_id":              rideID.String(),
			"passenger_account_id": claims.Subject,
			"service_type_code":    quote.ServiceTypeCode,
			"quoted_amount_minor":  quote.TotalAmountMinor,
			"currency":             quote.Currency,
			"pickup_lat":           req.PickupLat,
			"pickup_lng":           req.PickupLng,
			"pickup_address":       req.PickupAddress,
			"dropoff_lat":          req.DropoffLat,
			"dropoff_lng":          req.DropoffLng,
			"dropoff_address":      req.DropoffAddress,
		})
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}

		httpx.WriteJSON(w, http.StatusCreated, map[string]any{
			"id":                  rideID.String(),
			"status":              domain.StatusSearching,
			"payment_status":      "PENDING",
			"service_type_code":   quote.ServiceTypeCode,
			"quoted_amount_minor": quote.TotalAmountMinor,
			"currency":            quote.Currency,
		})
	})))

	// List own rides
	mux.Handle("GET /api/v1/rides", authMW(auth.RequirePermission("ride:read_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		rows, err := pool.Query(r.Context(), `
			SELECT id, passenger_account_id, COALESCE(driver_account_id::text, ''), service_type_code,
			       status, payment_status, payment_method, quoted_amount_minor, COALESCE(final_amount_minor, quoted_amount_minor),
			       currency, pickup_address, dropoff_address, requested_at, completed_at
			FROM rides
			WHERE passenger_account_id = $1 OR driver_account_id = $1
			ORDER BY requested_at DESC
			LIMIT 50
		`, claims.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var rid, paxID, drvID, svc, st, pSt, pm, cur, pAddr, dAddr string
			var qAmt, fAmt int64
			var reqAt, compAt any
			if err := rows.Scan(&rid, &paxID, &drvID, &svc, &st, &pSt, &pm, &qAmt, &fAmt, &cur, &pAddr, &dAddr, &reqAt, &compAt); err == nil {
				list = append(list, map[string]any{
					"id":                   rid,
					"passenger_account_id": paxID,
					"driver_account_id":    drvID,
					"service_type_code":    svc,
					"status":               st,
					"payment_status":       pSt,
					"payment_method":       pm,
					"quoted_amount_minor":  qAmt,
					"final_amount_minor":   fAmt,
					"currency":             cur,
					"pickup_address":       pAddr,
					"dropoff_address":      dAddr,
					"requested_at":         reqAt,
					"completed_at":         compAt,
				})
			}
		}
		if list == nil {
			list = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"rides": list})
	})))

	// Get ride details
	mux.Handle("GET /api/v1/rides/{id}", authMW(auth.RequirePermission("ride:read_own", func(w http.ResponseWriter, r *http.Request) {
		rid := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		var paxID, drvID, svc, st, pSt, pm, cur, pAddr, dAddr string
		var qAmt, fAmt int64
		var pLat, pLng, dLat, dLng float64
		var reqAt, compAt any
		err := pool.QueryRow(r.Context(), `
			SELECT passenger_account_id, COALESCE(driver_account_id::text, ''), service_type_code,
			       status, payment_status, payment_method, quoted_amount_minor, COALESCE(final_amount_minor, quoted_amount_minor),
			       currency, pickup_lat, pickup_lng, pickup_address, dropoff_lat, dropoff_lng, dropoff_address,
			       requested_at, completed_at
			FROM rides WHERE id = $1
		`, rid).Scan(&paxID, &drvID, &svc, &st, &pSt, &pm, &qAmt, &fAmt, &cur, &pLat, &pLng, &pAddr, &dLat, &dLng, &dAddr, &reqAt, &compAt)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "ride not found")
			return
		}
		isAdmin := slices.Contains(claims.Permissions, "ride:read_all") || slices.Contains(claims.Roles, "super_admin")
		if !isAdmin && paxID != claims.Subject && drvID != claims.Subject {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "not authorized for this ride")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"id":                   rid,
			"passenger_account_id": paxID,
			"driver_account_id":    drvID,
			"service_type_code":    svc,
			"status":               st,
			"payment_status":       pSt,
			"payment_method":       pm,
			"quoted_amount_minor":  qAmt,
			"final_amount_minor":   fAmt,
			"currency":             cur,
			"pickup_lat":           pLat,
			"pickup_lng":           pLng,
			"pickup_address":       pAddr,
			"dropoff_lat":          dLat,
			"dropoff_lng":          dLng,
			"dropoff_address":      dAddr,
			"requested_at":         reqAt,
			"completed_at":         compAt,
		})
	})))

	// Transition ride status
	mux.Handle("POST /api/v1/rides/{id}/status", authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Status string `json:"status"`
			Reason string `json:"reason"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Status == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "status required")
			return
		}

		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		var curStatus, paxID, drvID, pm, cur string
		var qAmt int64
		err = tx.QueryRow(r.Context(), `
			SELECT status, passenger_account_id, COALESCE(driver_account_id::text, ''), payment_method, quoted_amount_minor, currency
			FROM rides WHERE id = $1 FOR UPDATE
		`, rid).Scan(&curStatus, &paxID, &drvID, &pm, &qAmt, &cur)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "ride not found")
			return
		}
		if paxID != claims.Subject && drvID != claims.Subject && !slices.Contains(claims.Permissions, "ride:intervene") {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "not authorized")
			return
		}
		if !domain.CanTransition(curStatus, req.Status) {
			httpx.WriteError(w, http.StatusConflict, "invalid_transition", "cannot transition from "+curStatus+" to "+req.Status)
			return
		}

		if req.Status == domain.StatusCompleted {
			_, _ = tx.Exec(r.Context(), `
				UPDATE rides SET status = $1, final_amount_minor = quoted_amount_minor, completed_at = NOW(), updated_at = NOW()
				WHERE id = $2
			`, req.Status, rid)
			_ = events.EnqueueOutbox(r.Context(), tx, "ride-service", "ride.completed.v1", httpx.RequestIDFromContext(r.Context()), map[string]any{
				"ride_id":              rid,
				"passenger_account_id": paxID,
				"driver_account_id":    drvID,
				"final_amount_minor":   qAmt,
				"currency":             cur,
				"payment_method":       pm,
			})
		} else {
			_, _ = tx.Exec(r.Context(), `UPDATE rides SET status = $1, updated_at = NOW() WHERE id = $2`, req.Status, rid)
			if req.Status == domain.StatusInProgress {
				_ = events.EnqueueOutbox(r.Context(), tx, "ride-service", "ride.started.v1", httpx.RequestIDFromContext(r.Context()), map[string]any{"ride_id": rid})
			} else if req.Status == domain.StatusCancelled {
				_ = events.EnqueueOutbox(r.Context(), tx, "ride-service", "ride.cancelled.v1", httpx.RequestIDFromContext(r.Context()), map[string]any{"ride_id": rid, "reason": req.Reason})
			}
		}

		actorRole := "passenger"
		if drvID == claims.Subject {
			actorRole = "driver"
		}
		_, _ = tx.Exec(r.Context(), `
			INSERT INTO ride_status_history (id, ride_id, from_status, to_status, actor_account_id, actor_role, reason)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, id.NewV7(), rid, curStatus, req.Status, claims.Subject, actorRole, req.Reason)

		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"id": rid, "status": req.Status})
	})))

	// Submit post-ride rating & feedback
	mux.Handle("POST /api/v1/rides/{id}/feedback", authMW(auth.RequirePermission("ride:rate_own", func(w http.ResponseWriter, r *http.Request) {
		rid := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Rating  int    `json:"rating"`
			Comment string `json:"comment"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Rating < 1 || req.Rating > 5 {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "rating between 1 and 5 required")
			return
		}
		var paxID, status string
		if err := pool.QueryRow(r.Context(), `SELECT passenger_account_id, status FROM rides WHERE id = $1`, rid).Scan(&paxID, &status); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "ride not found")
			return
		}
		if paxID != claims.Subject {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "not authorized")
			return
		}
		if !domain.CanRate(status) {
			httpx.WriteError(w, http.StatusConflict, "invalid_state", "can only rate completed rides")
			return
		}
		_, err := pool.Exec(r.Context(), `
			INSERT INTO ride_feedback (id, ride_id, rater_account_id, rating, comment)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (ride_id, rater_account_id) DO UPDATE SET rating = EXCLUDED.rating, comment = EXCLUDED.comment
		`, id.NewV7(), rid, claims.Subject, req.Rating, req.Comment)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "feedback failed")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"rated": true, "rating": req.Rating})
	})))

	// Add intermediate stop
	mux.Handle("POST /api/v1/rides/{id}/stops", authMW(auth.RequirePermission("ride:request", func(w http.ResponseWriter, r *http.Request) {
		rid := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Address string  `json:"address"`
			Lat     float64 `json:"lat"`
			Lng     float64 `json:"lng"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Address == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "address required")
			return
		}
		var paxID, status string
		if err := pool.QueryRow(r.Context(), `SELECT passenger_account_id, status FROM rides WHERE id = $1`, rid).Scan(&paxID, &status); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "ride not found")
			return
		}
		if paxID != claims.Subject {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "not authorized")
			return
		}
		var nextSeq int
		_ = pool.QueryRow(r.Context(), `SELECT COALESCE(MAX(sequence_no), 0) + 1 FROM ride_stops WHERE ride_id = $1`, rid).Scan(&nextSeq)
		sid := id.NewV7()
		_, err := pool.Exec(r.Context(), `
			INSERT INTO ride_stops (id, ride_id, sequence_no, lat, lng, address)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, sid, rid, nextSeq, req.Lat, req.Lng, req.Address)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "insert stop failed")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": sid.String(), "sequence_no": nextSeq})
	})))

	// Modify destination
	mux.Handle("PATCH /api/v1/rides/{id}/destination", authMW(auth.RequirePermission("ride:request", func(w http.ResponseWriter, r *http.Request) {
		rid := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			DropoffAddress string  `json:"dropoff_address"`
			DropoffLat     float64 `json:"dropoff_lat"`
			DropoffLng     float64 `json:"dropoff_lng"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.DropoffAddress == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "dropoff_address required")
			return
		}
		var paxID, status string
		if err := pool.QueryRow(r.Context(), `SELECT passenger_account_id, status FROM rides WHERE id = $1`, rid).Scan(&paxID, &status); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "ride not found")
			return
		}
		if paxID != claims.Subject {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "not authorized")
			return
		}
		if !domain.CanModifyDestination(status) {
			httpx.WriteError(w, http.StatusConflict, "invalid_state", "destination cannot be changed in current state")
			return
		}
		_, err := pool.Exec(r.Context(), `
			UPDATE rides SET dropoff_address = $1, dropoff_lat = $2, dropoff_lng = $3, updated_at = NOW() WHERE id = $4
		`, req.DropoffAddress, req.DropoffLat, req.DropoffLng, rid)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "update failed")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"updated": true, "dropoff_address": req.DropoffAddress})
	})))

	// In-app ride chat: list messages
	mux.Handle("GET /api/v1/rides/{id}/messages", authMW(auth.RequirePermission("ride:read_own", func(w http.ResponseWriter, r *http.Request) {
		rid := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		var paxID, drvID string
		if err := pool.QueryRow(r.Context(), `SELECT passenger_account_id, COALESCE(driver_account_id::text, '') FROM rides WHERE id = $1`, rid).Scan(&paxID, &drvID); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "ride not found")
			return
		}
		if paxID != claims.Subject && drvID != claims.Subject {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "not authorized")
			return
		}
		rows, err := pool.Query(r.Context(), `
			SELECT id, sender_account_id, sender_role, body, created_at
			FROM ride_messages WHERE ride_id = $1 ORDER BY created_at ASC LIMIT 100
		`, rid)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var msgs []map[string]any
		for rows.Next() {
			var mid, sid, srole, body string
			var cat any
			if err := rows.Scan(&mid, &sid, &srole, &body, &cat); err == nil {
				msgs = append(msgs, map[string]any{"id": mid, "sender_account_id": sid, "sender_role": srole, "body": body, "created_at": cat})
			}
		}
		if msgs == nil {
			msgs = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"messages": msgs})
	})))

	// In-app ride chat: send message
	mux.Handle("POST /api/v1/rides/{id}/messages", authMW(auth.RequirePermission("ride:read_own", func(w http.ResponseWriter, r *http.Request) {
		rid := r.PathValue("id")
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			Body string `json:"body"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Body == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "message body required")
			return
		}
		var paxID, drvID string
		if err := pool.QueryRow(r.Context(), `SELECT passenger_account_id, COALESCE(driver_account_id::text, '') FROM rides WHERE id = $1`, rid).Scan(&paxID, &drvID); err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "ride not found")
			return
		}
		if paxID != claims.Subject && drvID != claims.Subject {
			httpx.WriteError(w, http.StatusForbidden, "forbidden", "not authorized")
			return
		}
		role := "passenger"
		if drvID == claims.Subject {
			role = "driver"
		}
		mid := id.NewV7()
		_, err := pool.Exec(r.Context(), `
			INSERT INTO ride_messages (id, ride_id, sender_account_id, sender_role, body)
			VALUES ($1, $2, $3, $4, $5)
		`, mid, rid, claims.Subject, role, req.Body)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "insert failed")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": mid.String(), "sender_role": role, "body": req.Body})
	})))

	port := config.EnvString("PORT", "8084")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}

type quoteResp struct {
	ID                 string    `json:"id"`
	PassengerAccountID string    `json:"passenger_account_id"`
	ServiceTypeCode    string    `json:"service_type_code"`
	TotalAmountMinor   int64     `json:"total_amount_minor"`
	Currency           string    `json:"currency"`
	ExpiresAt          time.Time `json:"expires_at"`
}

func fetchQuote(ctx context.Context, client *http.Client, pricingURL, quoteID string) (*quoteResp, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pricingURL+"/api/v1/pricing/quotes/"+quoteID, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return nil, http.ErrNoLocation
	}
	defer resp.Body.Close()
	var q quoteResp
	if err := json.NewDecoder(resp.Body).Decode(&q); err != nil {
		return nil, err
	}
	return &q, nil
}

func startOfferAcceptedConsumer(ctx context.Context, js jetstream.JetStream, pool *pgxpool.Pool, log interface{ Info(string, ...any); Warn(string, ...any) }) {
	cons, err := js.CreateOrUpdateConsumer(ctx, "BAVOO_EVENTS", jetstream.ConsumerConfig{
		Durable:       "ride_service_offer_accepted",
		FilterSubject: "bavoo.events.dispatch.offer.accepted.v1",
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		log.Warn("consumer_create_failed", "err", err)
		return
	}
	_, _ = cons.Consume(func(msg jetstream.Msg) {
		var env events.Envelope
		if err := json.Unmarshal(msg.Data(), &env); err != nil {
			_ = msg.Ack()
			return
		}
		var p struct {
			RideID          string `json:"ride_id"`
			DriverAccountID string `json:"driver_account_id"`
		}
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			_ = msg.Ack()
			return
		}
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
		_, _ = tx.Exec(ctx, `
			UPDATE rides SET driver_account_id = $1, status = $2, updated_at = NOW()
			WHERE id = $3 AND status = 'SEARCHING'
		`, p.DriverAccountID, domain.StatusDriverAssigned, p.RideID)
		_, _ = tx.Exec(ctx, `
			INSERT INTO ride_status_history (id, ride_id, from_status, to_status, actor_account_id, actor_role, reason)
			VALUES ($1, $2, 'SEARCHING', $3, $4, 'driver', 'driver accepted offer')
		`, id.NewV7(), p.RideID, domain.StatusDriverAssigned, p.DriverAccountID)
		_ = events.EnqueueOutbox(ctx, tx, "ride-service", "ride.driver_assigned.v1", env.CorrelationID, p)
		if err := tx.Commit(ctx); err == nil {
			_ = msg.Ack()
		}
	})
}

func startPaymentSucceededConsumer(ctx context.Context, js jetstream.JetStream, pool *pgxpool.Pool, log interface{ Warn(string, ...any) }) {
	cons, err := js.CreateOrUpdateConsumer(ctx, "BAVOO_EVENTS", jetstream.ConsumerConfig{
		Durable:       "ride_service_payment_succeeded",
		FilterSubject: "bavoo.events.payment.succeeded.v1",
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		log.Warn("payment_consumer_failed", "err", err)
		return
	}
	_, _ = cons.Consume(func(msg jetstream.Msg) {
		var env events.Envelope
		if err := json.Unmarshal(msg.Data(), &env); err != nil {
			_ = msg.Ack()
			return
		}
		var p struct {
			RideID string `json:"ride_id"`
		}
		_ = json.Unmarshal(env.Payload, &p)
		_, _ = pool.Exec(ctx, `UPDATE rides SET payment_status = 'PAID', updated_at = NOW() WHERE id = $1`, p.RideID)
		_ = msg.Ack()
	})
}
