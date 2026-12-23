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
)

func main() {
	log := logger.New("operations-service", config.EnvString("LOG_LEVEL", "info"))
	ctx := context.Background()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://operations_user:operations_pass@localhost:5432/operations_db?sslmode=disable"))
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
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "operations-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// Submit support ticket
	mux.Handle("POST /api/v1/operations/tickets", authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			RideID   *string `json:"ride_id"`
			Category string  `json:"category"`
			Subject  string  `json:"subject"`
			Body     string  `json:"body"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Subject == "" || req.Body == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "subject and body required")
			return
		}
		if req.Category == "" {
			req.Category = "general"
		}
		tid := id.NewV7()
		_, err := pool.Exec(r.Context(), `
			INSERT INTO support_tickets (id, reporter_account_id, ride_id, category, subject)
			VALUES ($1, $2, $3, $4, $5)
		`, tid, claims.Subject, req.RideID, req.Category, req.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "failed to create ticket")
			return
		}
		_, _ = pool.Exec(r.Context(), `
			INSERT INTO support_messages (id, ticket_id, sender_account_id, body) VALUES ($1, $2, $3, $4)
		`, id.NewV7(), tid, claims.Subject, req.Body)
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": tid.String(), "status": "OPEN"})
	})))

	mux.Handle("GET /api/v1/operations/tickets", authMW(auth.RequirePermission("support:manage", func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `SELECT id, reporter_account_id, category, status, subject, created_at FROM support_tickets ORDER BY created_at DESC LIMIT 50`)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var tid, rep, cat, st, subj string
			var cr any
			if err := rows.Scan(&tid, &rep, &cat, &st, &subj, &cr); err == nil {
				list = append(list, map[string]any{"id": tid, "reporter_account_id": rep, "category": cat, "status": st, "subject": subj, "created_at": cr})
			}
		}
		if list == nil {
			list = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"tickets": list})
	})))

	// Safety / SOS incident
	mux.Handle("POST /api/v1/operations/safety-incidents", authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var req struct {
			RideID   *string `json:"ride_id"`
			Severity string  `json:"severity"`
			Summary  string  `json:"summary"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Summary == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "summary required")
			return
		}
		if req.Severity == "" {
			req.Severity = "HIGH"
		}
		iid := id.NewV7()
		_, err := pool.Exec(r.Context(), `
			INSERT INTO safety_incidents (id, ride_id, reporter_account_id, severity, summary)
			VALUES ($1, $2, $3, $4, $5)
		`, iid, req.RideID, claims.Subject, req.Severity, req.Summary)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "failed to create incident")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": iid.String(), "status": "OPEN"})
	})))

	mux.Handle("GET /api/v1/operations/safety-incidents", authMW(auth.RequirePermission("safety:manage", func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `SELECT id, reporter_account_id, severity, status, summary, created_at FROM safety_incidents ORDER BY created_at DESC LIMIT 50`)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var iid, rep, sev, st, sum string
			var cr any
			if err := rows.Scan(&iid, &rep, &sev, &st, &sum, &cr); err == nil {
				list = append(list, map[string]any{"id": iid, "reporter_account_id": rep, "severity": sev, "status": st, "summary": sum, "created_at": cr})
			}
		}
		if list == nil {
			list = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"incidents": list})
	})))

	mux.Handle("GET /api/v1/operations/audit-logs", authMW(auth.RequirePermission("audit:read", func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `SELECT id, actor_account_id, actor_role, action, target_type, created_at FROM admin_audit_logs ORDER BY created_at DESC LIMIT 50`)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "query failed")
			return
		}
		defer rows.Close()
		var list []map[string]any
		for rows.Next() {
			var aid, actor, role, act, ttype string
			var cr any
			if err := rows.Scan(&aid, &actor, &role, &act, &ttype, &cr); err == nil {
				list = append(list, map[string]any{"id": aid, "actor_account_id": actor, "actor_role": role, "action": act, "target_type": ttype, "created_at": cr})
			}
		}
		if list == nil {
			list = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"audit_logs": list})
	})))

	port := config.EnvString("PORT", "8090")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}
