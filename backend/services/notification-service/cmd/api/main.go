package main

import (
	"context"
	"encoding/json"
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
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	log := logger.New("notification-service", config.EnvString("LOG_LEVEL", "info"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://notification_user:notification_pass@localhost:5432/notification_db?sslmode=disable"))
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
			startEventConsumer(ctx, js, pool, log)
		}
	}

	verifier := auth.NewJWKSVerifier(config.EnvString("JWKS_URL", "http://localhost:8081/.well-known/jwks.json"))
	authMW := auth.Middleware(verifier)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "notification-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	mux.Handle("GET /api/v1/notifications/me", authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		rows, err := pool.Query(r.Context(), `
			SELECT id, channel, title, body, created_at
			FROM notifications WHERE recipient_account_id = $1 ORDER BY created_at DESC LIMIT 30
		`, claims.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var nid, ch, title, body string
			var cat any
			if err := rows.Scan(&nid, &ch, &title, &body, &cat); err == nil {
				list = append(list, map[string]any{"id": nid, "channel": ch, "title": title, "body": body, "created_at": cat})
			}
		}
		if list == nil {
			list = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"notifications": list})
	})))

	port := config.EnvString("PORT", "8089")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}

func startEventConsumer(ctx context.Context, js jetstream.JetStream, pool *pgxpool.Pool, log interface{ Warn(string, ...any) }) {
	cons, err := js.CreateOrUpdateConsumer(ctx, "BAVOO_EVENTS", jetstream.ConsumerConfig{
		Durable:       "notification_service_all",
		FilterSubject: "bavoo.events.>",
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		log.Warn("notif_consumer_failed", "err", err)
		return
	}
	_, _ = cons.Consume(func(msg jetstream.Msg) {
		var env events.Envelope
		if err := json.Unmarshal(msg.Data(), &env); err != nil {
			_ = msg.Ack()
			return
		}
		var payload map[string]any
		_ = json.Unmarshal(env.Payload, &payload)

		var recipient string
		var title, body string
		switch env.EventType {
		case "dispatch.offer.created.v1":
			recipient, _ = payload["driver_account_id"].(string)
			title = "New Ride Offer"
			body = "You have a new ride offer waiting."
		case "ride.driver_assigned.v1":
			recipient, _ = payload["passenger_account_id"].(string)
			title = "Driver Assigned"
			body = "A driver has accepted your ride and is on the way."
		case "ride.completed.v1":
			recipient, _ = payload["passenger_account_id"].(string)
			title = "Ride Completed"
			body = "Thank you for riding with Bavoo Taxi."
		}
		if recipient != "" {
			nid := id.NewV7()
			_, _ = pool.Exec(ctx, `
				INSERT INTO notifications (id, recipient_account_id, channel, title, body, metadata)
				VALUES ($1, $2, 'IN_APP', $3, $4, $5)
			`, nid, recipient, title, body, env.Payload)
			_, _ = pool.Exec(ctx, `
				INSERT INTO notification_deliveries (id, notification_id, status) VALUES ($1, $2, 'DELIVERED')
			`, id.NewV7(), nid)
		}
		_ = msg.Ack()
	})
}
