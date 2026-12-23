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
	"github.com/bavoo/bavoo/services/payment-wallet-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

var platformAccountID = "00000000-0000-7000-8000-000000000001"

func main() {
	log := logger.New("payment-wallet-service", config.EnvString("LOG_LEVEL", "info"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewPool(ctx, config.EnvString("DATABASE_URL", "postgres://payment_user:payment_pass@localhost:5432/payment_db?sslmode=disable"))
	if err != nil {
		log.Error("db_connect_failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "./migrations"); err != nil {
		log.Error("migrations_failed", "err", err)
		os.Exit(1)
	}
	_, _ = pool.Exec(ctx, `
		INSERT INTO wallet_accounts (id, owner_account_id, owner_type, currency, balance_minor)
		VALUES ($1, $2, 'PLATFORM', 'USD', 0)
		ON CONFLICT (owner_account_id, owner_type, currency) DO NOTHING
	`, id.NewV7(), platformAccountID)

	nc, err := nats.Connect(config.EnvString("NATS_URL", "nats://localhost:4222"))
	if err == nil {
		defer nc.Close()
		if js, err := events.EnsureStream(ctx, nc); err == nil {
			events.StartOutboxRelay(ctx, pool, js, log)
			startRideCompletedConsumer(ctx, js, pool, log)
		}
	}

	verifier := auth.NewJWKSVerifier(config.EnvString("JWKS_URL", "http://localhost:8081/.well-known/jwks.json"))
	authMW := auth.Middleware(verifier)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "payment-wallet-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// Get or create passenger internal wallet
	mux.Handle("GET /api/v1/payments/wallet/me", authMW(auth.RequirePermission("wallet:read_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		walletID, balance, err := ensureWallet(r.Context(), pool, claims.Subject, "PASSENGER", "USD")
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "wallet lookup failed")
			return
		}
		rows, _ := pool.Query(r.Context(), `
			SELECT le.id, le.direction, le.amount_minor, le.currency, lj.description, le.created_at
			FROM ledger_entries le
			JOIN ledger_journals lj ON lj.id = le.journal_id
			WHERE le.wallet_account_id = $1
			ORDER BY le.created_at DESC LIMIT 20
		`, walletID)
		var entries []map[string]any
		if rows != nil {
			for rows.Next() {
				var eid, dir, cur, desc string
				var amt int64
				var cat any
				if err := rows.Scan(&eid, &dir, &amt, &cur, &desc, &cat); err == nil {
					entries = append(entries, map[string]any{
						"id": eid, "direction": dir, "amount_minor": amt, "currency": cur, "description": desc, "created_at": cat,
					})
				}
			}
			rows.Close()
		}
		if entries == nil {
			entries = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"wallet_id":     walletID,
			"currency":      "USD",
			"balance_minor": balance,
			"entries":       entries,
		})
	})))

	// Sandbox wallet top-up with Idempotency-Key
	mux.Handle("POST /api/v1/payments/wallet/topup", authMW(auth.RequirePermission("payment:pay_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		idemKey := r.Header.Get("Idempotency-Key")
		if idemKey == "" {
			httpx.WriteError(w, http.StatusBadRequest, "missing_idempotency_key", "Idempotency-Key header is required")
			return
		}
		var req struct {
			AmountMinor int64 `json:"amount_minor"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.AmountMinor <= 0 {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_amount", "positive integer amount_minor required")
			return
		}

		walletID, _, err := ensureWallet(r.Context(), pool, claims.Subject, "PASSENGER", "USD")
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "wallet error")
			return
		}
		platWalletID, _, _ := ensureWallet(r.Context(), pool, platformAccountID, "PLATFORM", "USD")

		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		journalID := id.NewV7()
		tag, err := tx.Exec(r.Context(), `
			INSERT INTO ledger_journals (id, reference_type, reference_id, idempotency_key, description)
			VALUES ($1, 'WALLET_TOPUP', $2, $3, 'Sandbox wallet top-up')
			ON CONFLICT (idempotency_key) DO NOTHING
		`, journalID, walletID, idemKey)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "journal failed")
			return
		}
		if tag.RowsAffected() > 0 {
			_, _ = tx.Exec(r.Context(), `
				INSERT INTO ledger_entries (id, journal_id, wallet_account_id, direction, amount_minor, currency)
				VALUES ($1, $2, $3, 'DEBIT', $4, 'USD'),
				       ($5, $2, $6, 'CREDIT', $4, 'USD')
			`, id.NewV7(), journalID, platWalletID, req.AmountMinor, id.NewV7(), walletID)
			_, _ = tx.Exec(r.Context(), `UPDATE wallet_accounts SET balance_minor = balance_minor + $1, updated_at = NOW() WHERE id = $2`, req.AmountMinor, walletID)
		}
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}
		var newBal int64
		_ = pool.QueryRow(r.Context(), `SELECT balance_minor FROM wallet_accounts WHERE id = $1`, walletID).Scan(&newBal)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"balance_minor": newBal, "currency": "USD"})
	})))

	// Driver earnings & commissions
	mux.Handle("GET /api/v1/payments/driver/earnings", authMW(auth.RequirePermission("wallet:read_own", func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var avail, pending int64
		err := pool.QueryRow(r.Context(), `SELECT available_minor, pending_minor FROM driver_balances WHERE driver_account_id = $1`, claims.Subject).Scan(&avail, &pending)
		if err != nil {
			avail, pending = 0, 0
		}
		rows, _ := pool.Query(r.Context(), `
			SELECT ride_id, gross_amount_minor, commission_minor, net_driver_minor, currency, created_at
			FROM commissions WHERE driver_account_id = $1 ORDER BY created_at DESC LIMIT 20
		`, claims.Subject)
		var items []map[string]any
		if rows != nil {
			for rows.Next() {
				var rid, cur string
				var gross, comm, net int64
				var cat any
				if err := rows.Scan(&rid, &gross, &comm, &net, &cur, &cat); err == nil {
					items = append(items, map[string]any{
						"ride_id": rid, "gross_amount_minor": gross, "commission_minor": comm,
						"net_driver_minor": net, "currency": cur, "created_at": cat,
					})
				}
			}
			rows.Close()
		}
		if items == nil {
			items = []map[string]any{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"available_minor": avail,
			"pending_minor":   pending,
			"currency":        "USD",
			"commissions":     items,
		})
	})))

	// Ride payment receipt
	mux.Handle("GET /api/v1/payments/rides/{rideId}", authMW(auth.RequirePermission("wallet:read_own", func(w http.ResponseWriter, r *http.Request) {
		rideID := r.PathValue("rideId")
		var intentID, method, status, cur string
		var amount int64
		var cat any
		err := pool.QueryRow(r.Context(), `
			SELECT id, payment_method, amount_minor, currency, status, created_at
			FROM payment_intents WHERE ride_id = $1
		`, rideID).Scan(&intentID, &method, &amount, &cur, &status, &cat)
		if err != nil {
			httpx.WriteError(w, http.StatusNotFound, "not_found", "payment receipt not found")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"payment_intent_id": intentID,
			"ride_id":           rideID,
			"payment_method":    method,
			"amount_minor":      amount,
			"currency":          cur,
			"status":            status,
			"created_at":        cat,
		})
	})))

	port := config.EnvString("PORT", "8088")
	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}

func ensureWallet(ctx context.Context, pool *pgxpool.Pool, ownerID, ownerType, currency string) (string, int64, error) {
	var wid string
	var bal int64
	err := pool.QueryRow(ctx, `SELECT id, balance_minor FROM wallet_accounts WHERE owner_account_id = $1 AND owner_type = $2 AND currency = $3`, ownerID, ownerType, currency).Scan(&wid, &bal)
	if err == nil {
		return wid, bal, nil
	}
	newID := id.NewV7()
	_, err = pool.Exec(ctx, `
		INSERT INTO wallet_accounts (id, owner_account_id, owner_type, currency, balance_minor)
		VALUES ($1, $2, $3, $4, 0)
		ON CONFLICT (owner_account_id, owner_type, currency) DO NOTHING
	`, newID, ownerID, ownerType, currency)
	if err != nil {
		return "", 0, err
	}
	err = pool.QueryRow(ctx, `SELECT id, balance_minor FROM wallet_accounts WHERE owner_account_id = $1 AND owner_type = $2 AND currency = $3`, ownerID, ownerType, currency).Scan(&wid, &bal)
	return wid, bal, err
}

func startRideCompletedConsumer(ctx context.Context, js jetstream.JetStream, pool *pgxpool.Pool, log interface{ Warn(string, ...any); Info(string, ...any) }) {
	cons, err := js.CreateOrUpdateConsumer(ctx, "BAVOO_EVENTS", jetstream.ConsumerConfig{
		Durable:       "payment_service_ride_completed",
		FilterSubject: "bavoo.events.ride.completed.v1",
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
			RideID             string `json:"ride_id"`
			PassengerAccountID string `json:"passenger_account_id"`
			DriverAccountID    string `json:"driver_account_id"`
			FinalAmountMinor   int64  `json:"final_amount_minor"`
			Currency           string `json:"currency"`
			PaymentMethod      string `json:"payment_method"`
		}
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			_ = msg.Ack()
			return
		}
		if p.Currency == "" {
			p.Currency = "USD"
		}

		paxWalletID, _, _ := ensureWallet(ctx, pool, p.PassengerAccountID, "PASSENGER", p.Currency)
		drvWalletID, _, _ := ensureWallet(ctx, pool, p.DriverAccountID, "DRIVER", p.Currency)
		platWalletID, _, _ := ensureWallet(ctx, pool, platformAccountID, "PLATFORM", p.Currency)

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

		intentID := id.NewV7()
		_, _ = tx.Exec(ctx, `
			INSERT INTO payment_intents (id, ride_id, payer_account_id, payment_method, amount_minor, currency, status, idempotency_key)
			VALUES ($1, $2, $3, $4, $5, $6, 'SUCCEEDED', $7)
			ON CONFLICT (ride_id) DO NOTHING
		`, intentID, p.RideID, p.PassengerAccountID, p.PaymentMethod, p.FinalAmountMinor, p.Currency, "ride-pay-"+p.RideID)

		_, _ = tx.Exec(ctx, `
			INSERT INTO payment_transactions (id, payment_intent_id, provider, provider_tx_ref, amount_minor, currency, status)
			VALUES ($1, $2, $3, $4, $5, $6, 'SUCCEEDED')
		`, id.NewV7(), intentID, "bavoo_sandbox_"+p.PaymentMethod, "tx-"+p.RideID, p.FinalAmountMinor, p.Currency)

		commMinor, netDriverMinor := domain.ComputeCommission(p.FinalAmountMinor)
		journalID := id.NewV7()
		_, _ = tx.Exec(ctx, `
			INSERT INTO ledger_journals (id, reference_type, reference_id, idempotency_key, description)
			VALUES ($1, 'RIDE_PAYMENT', $2, $3, 'Ride fare settlement')
			ON CONFLICT (idempotency_key) DO NOTHING
		`, journalID, p.RideID, "journal-ride-"+p.RideID)

		if p.FinalAmountMinor > 0 {
			_, _ = tx.Exec(ctx, `
				INSERT INTO ledger_entries (id, journal_id, wallet_account_id, direction, amount_minor, currency)
				VALUES ($1, $2, $3, 'DEBIT', $4, $5),
				       ($6, $2, $7, 'CREDIT', $8, $5),
				       ($9, $2, $10, 'CREDIT', $11, $5)
			`, id.NewV7(), journalID, paxWalletID, p.FinalAmountMinor, p.Currency,
				id.NewV7(), drvWalletID, netDriverMinor,
				id.NewV7(), platWalletID, commMinor)

			if p.PaymentMethod == "WALLET" {
				_, _ = tx.Exec(ctx, `UPDATE wallet_accounts SET balance_minor = balance_minor - $1, updated_at = NOW() WHERE id = $2`, p.FinalAmountMinor, paxWalletID)
			}
			_, _ = tx.Exec(ctx, `UPDATE wallet_accounts SET balance_minor = balance_minor + $1, updated_at = NOW() WHERE id = $2`, netDriverMinor, drvWalletID)
		}

		_, _ = tx.Exec(ctx, `
			INSERT INTO commissions (id, ride_id, driver_account_id, gross_amount_minor, commission_minor, net_driver_minor, currency)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (ride_id) DO NOTHING
		`, id.NewV7(), p.RideID, p.DriverAccountID, p.FinalAmountMinor, commMinor, netDriverMinor, p.Currency)

		_, _ = tx.Exec(ctx, `
			INSERT INTO driver_balances (driver_account_id, currency, available_minor, pending_minor)
			VALUES ($1, $2, $3, 0)
			ON CONFLICT (driver_account_id) DO UPDATE SET available_minor = driver_balances.available_minor + $3, updated_at = NOW()
		`, p.DriverAccountID, p.Currency, netDriverMinor)

		_ = events.EnqueueOutbox(ctx, tx, "payment-wallet-service", "payment.succeeded.v1", env.CorrelationID, map[string]any{
			"payment_intent_id": intentID.String(),
			"ride_id":           p.RideID,
			"amount_minor":      p.FinalAmountMinor,
			"currency":          p.Currency,
		})

		if err := tx.Commit(ctx); err == nil {
			_ = msg.Ack()
		}
	})
}
