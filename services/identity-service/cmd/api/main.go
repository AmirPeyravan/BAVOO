package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/auth"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/config"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/db"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/httpx"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/bavoo/bavoo/packages/shared-technical-libraries/logger"
	"github.com/bavoo/bavoo/services/identity-service/internal/adapters/postgres"
	"github.com/bavoo/bavoo/services/identity-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	log := logger.New("identity-service", config.EnvString("LOG_LEVEL", "info"))
	ctx := context.Background()

	dsn := config.EnvString("DATABASE_URL", "postgres://identity_user:identity_pass@localhost:5432/identity_db?sslmode=disable")
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		log.Error("db_connect_failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, "./migrations"); err != nil {
		log.Error("migrations_failed", "err", err)
		os.Exit(1)
	}
	if err := postgres.SeedRBAC(ctx, pool); err != nil {
		log.Error("rbac_seed_failed", "err", err)
		os.Exit(1)
	}

	var rdb *redis.Client
	if opt, err := redis.ParseURL(config.EnvString("REDIS_URL", "redis://localhost:6379/0")); err == nil {
		rdb = redis.NewClient(opt)
		defer rdb.Close()
	}

	km, err := domain.NewKeyManager()
	if err != nil {
		log.Error("key_manager_failed", "err", err)
		os.Exit(1)
	}

	devOTP := config.EnvString("APP_ENV", "development") == "development" && config.EnvBool("DEV_OTP_MODE", true)
	port := config.EnvString("PORT", "8081")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "identity-service"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "not_ready", "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /.well-known/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, km.JWKS())
	})

	// Request OTP
	mux.HandleFunc("POST /api/v1/identity/otp/request", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			PhoneE164 string `json:"phone_e164"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || !domain.ValidatePhoneE164(req.PhoneE164) {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_phone", "valid E.164 phone_e164 is required")
			return
		}
		if rdb != nil {
			key := fmt.Sprintf("otp:rl:%s", req.PhoneE164)
			cnt, _ := rdb.Incr(r.Context(), key).Result()
			if cnt == 1 {
				rdb.Expire(r.Context(), key, time.Minute)
			}
			if cnt > 10 {
				httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "too many OTP requests")
				return
			}
		}

		fixed := ""
		if devOTP {
			fixed = "123456"
		}
		code, err := domain.GenerateNumericOTP(fixed)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "otp_gen_failed", "could not generate OTP")
			return
		}

		challengeID := id.NewV7()
		_, err = pool.Exec(r.Context(), `
			INSERT INTO otp_challenges (id, phone_e164, code_hash, expires_at)
			VALUES ($1, $2, $3, $4)
		`, challengeID, req.PhoneE164, domain.HashSecret(code), time.Now().UTC().Add(5*time.Minute))
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "failed to store OTP challenge")
			return
		}

		resp := map[string]any{
			"challenge_id": challengeID.String(),
			"expires_in":   300,
		}
		if devOTP {
			resp["dev_otp"] = code
		}
		httpx.WriteJSON(w, http.StatusOK, resp)
	})

	// Verify OTP
	mux.HandleFunc("POST /api/v1/identity/otp/verify", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			PhoneE164 string `json:"phone_e164"`
			Code      string `json:"code"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || !domain.ValidatePhoneE164(req.PhoneE164) || len(req.Code) != 6 {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "phone_e164 and 6-digit code are required")
			return
		}

		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "transaction error")
			return
		}
		defer tx.Rollback(r.Context())

		var chID string
		var codeHash string
		var attempts, maxAttempts int
		var expiresAt time.Time
		err = tx.QueryRow(r.Context(), `
			SELECT id, code_hash, attempts, max_attempts, expires_at
			FROM otp_challenges
			WHERE phone_e164 = $1 AND consumed_at IS NULL
			ORDER BY created_at DESC
			LIMIT 1
			FOR UPDATE
		`, req.PhoneE164).Scan(&chID, &codeHash, &attempts, &maxAttempts, &expiresAt)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, "invalid_otp", "no active OTP challenge")
			return
		}
		if time.Now().UTC().After(expiresAt) || attempts >= maxAttempts {
			httpx.WriteError(w, http.StatusUnauthorized, "otp_expired", "OTP expired or attempts exceeded")
			return
		}
		if domain.HashSecret(req.Code) != codeHash {
			_, _ = tx.Exec(r.Context(), `UPDATE otp_challenges SET attempts = attempts + 1 WHERE id = $1`, chID)
			_ = tx.Commit(r.Context())
			httpx.WriteError(w, http.StatusUnauthorized, "invalid_otp", "incorrect verification code")
			return
		}
		_, _ = tx.Exec(r.Context(), `UPDATE otp_challenges SET consumed_at = NOW() WHERE id = $1`, chID)

		var accountID string
		err = tx.QueryRow(r.Context(), `SELECT account_id FROM phone_identities WHERE phone_e164 = $1`, req.PhoneE164).Scan(&accountID)
		if err == pgx.ErrNoRows {
			newAccID := id.NewV7()
			accountID = newAccID.String()
			if _, err := tx.Exec(r.Context(), `INSERT INTO accounts (id) VALUES ($1)`, newAccID); err != nil {
				httpx.WriteError(w, http.StatusInternalServerError, "db_error", "account creation failed")
				return
			}
			if _, err := tx.Exec(r.Context(), `
				INSERT INTO phone_identities (id, account_id, phone_e164, is_verified, verified_at)
				VALUES ($1, $2, $3, TRUE, NOW())
			`, id.NewV7(), newAccID, req.PhoneE164); err != nil {
				httpx.WriteError(w, http.StatusInternalServerError, "db_error", "phone identity failed")
				return
			}
			_, _ = tx.Exec(r.Context(), `
				INSERT INTO account_roles (account_id, role_id)
				SELECT $1, id FROM roles WHERE name = 'passenger'
				ON CONFLICT DO NOTHING
			`, newAccID)
		} else if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "lookup failed")
			return
		}

		refreshRaw, err := domain.GenerateOpaqueToken()
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "token_error", "failed to create session")
			return
		}
		sessionID := id.NewV7().String()
		_, err = tx.Exec(r.Context(), `
			INSERT INTO sessions (id, account_id, refresh_token_hash, user_agent, ip_address, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, sessionID, accountID, domain.HashSecret(refreshRaw), r.UserAgent(), r.RemoteAddr, time.Now().UTC().Add(30*24*time.Hour))
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "session store failed")
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}

		roles, perms, err := loadAccountRBAC(r.Context(), pool, accountID)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "rbac_error", "failed to load roles")
			return
		}
		accessToken, err := km.SignAccessToken(accountID, sessionID, roles, perms, 15*time.Minute)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "token_error", "failed to sign token")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"access_token":  accessToken,
			"refresh_token": refreshRaw,
			"token_type":    "Bearer",
			"expires_in":    900,
			"account_id":    accountID,
			"phone_e164":    req.PhoneE164,
			"roles":         roles,
			"permissions":   perms,
		})
	})

	// Refresh Token (with rotation)
	mux.HandleFunc("POST /api/v1/identity/token/refresh", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.RefreshToken == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "refresh_token required")
			return
		}
		tx, err := pool.Begin(r.Context())
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "tx failed")
			return
		}
		defer tx.Rollback(r.Context())

		var oldSessID, accountID string
		var expiresAt time.Time
		var revokedAt *time.Time
		err = tx.QueryRow(r.Context(), `
			SELECT id, account_id, expires_at, revoked_at
			FROM sessions WHERE refresh_token_hash = $1 FOR UPDATE
		`, domain.HashSecret(req.RefreshToken)).Scan(&oldSessID, &accountID, &expiresAt, &revokedAt)
		if err != nil || revokedAt != nil || time.Now().UTC().After(expiresAt) {
			httpx.WriteError(w, http.StatusUnauthorized, "invalid_refresh_token", "refresh token invalid or expired")
			return
		}
		_, _ = tx.Exec(r.Context(), `UPDATE sessions SET revoked_at = NOW() WHERE id = $1`, oldSessID)

		newRefresh, _ := domain.GenerateOpaqueToken()
		newSessID := id.NewV7().String()
		_, _ = tx.Exec(r.Context(), `
			INSERT INTO sessions (id, account_id, refresh_token_hash, user_agent, ip_address, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, newSessID, accountID, domain.HashSecret(newRefresh), r.UserAgent(), r.RemoteAddr, time.Now().UTC().Add(30*24*time.Hour))
		if err := tx.Commit(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "commit failed")
			return
		}

		roles, perms, _ := loadAccountRBAC(r.Context(), pool, accountID)
		accessToken, _ := km.SignAccessToken(accountID, newSessID, roles, perms, 15*time.Minute)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"access_token":  accessToken,
			"refresh_token": newRefresh,
			"token_type":    "Bearer",
			"expires_in":    900,
			"account_id":    accountID,
			"roles":         roles,
			"permissions":   perms,
		})
	})

	// Local JWKS verifier for protected identity endpoints
	verifier := auth.NewJWKSVerifier(fmt.Sprintf("http://127.0.0.1:%s/.well-known/jwks.json", port))
	authMW := auth.Middleware(verifier)

	mux.Handle("GET /api/v1/identity/me", authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		var phone string
		_ = pool.QueryRow(r.Context(), `SELECT phone_e164 FROM phone_identities WHERE account_id = $1 LIMIT 1`, claims.Subject).Scan(&phone)
		roles, perms, _ := loadAccountRBAC(r.Context(), pool, claims.Subject)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"account_id":  claims.Subject,
			"phone_e164":  phone,
			"roles":       roles,
			"permissions": perms,
		})
	})))

	// Enroll as driver (adds 'driver' role only; approval is handled by driver-service)
	mux.Handle("POST /api/v1/identity/driver-role/enroll", authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := auth.ClaimsFromContext(r.Context())
		_, err := pool.Exec(r.Context(), `
			INSERT INTO account_roles (account_id, role_id)
			SELECT $1, id FROM roles WHERE name = 'driver'
			ON CONFLICT DO NOTHING
		`, claims.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "could not enroll driver role")
			return
		}
		roles, perms, _ := loadAccountRBAC(r.Context(), pool, claims.Subject)
		accessToken, _ := km.SignAccessToken(claims.Subject, claims.SessionID, roles, perms, 15*time.Minute)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"account_id":   claims.Subject,
			"roles":        roles,
			"permissions":  perms,
			"access_token": accessToken,
		})
	})))

	// Admin role assignment (Super Admin only)
	mux.Handle("POST /api/v1/identity/accounts/{id}/roles", authMW(auth.RequirePermission("identity.roles:assign", func(w http.ResponseWriter, r *http.Request) {
		targetID := r.PathValue("id")
		var req struct {
			Role string `json:"role"`
		}
		if err := httpx.DecodeJSON(r, &req); err != nil || req.Role == "" {
			httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "role is required")
			return
		}
		claims, _ := auth.ClaimsFromContext(r.Context())
		tag, err := pool.Exec(r.Context(), `
			INSERT INTO account_roles (account_id, role_id, granted_by)
			SELECT $1, id, $3 FROM roles WHERE name = $2
			ON CONFLICT DO NOTHING
		`, targetID, req.Role, claims.Subject)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "db_error", "failed to assign role")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"assigned": tag.RowsAffected() > 0, "role": req.Role})
	})))

	handler := httpx.RecoverMiddleware(log)(httpx.RequestIDMiddleware(log)(mux))
	if err := httpx.ServeWithGracefulShutdown(":"+port, handler, log); err != nil {
		log.Error("server_error", "err", err)
		os.Exit(1)
	}
}

func loadAccountRBAC(ctx context.Context, pool *pgxpool.Pool, accountID string) ([]string, []string, error) {
	rows, err := pool.Query(ctx, `
		SELECT r.name
		FROM account_roles ar
		JOIN roles r ON r.id = ar.role_id
		WHERE ar.account_id = $1
		ORDER BY r.name
	`, accountID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			roles = append(roles, name)
		}
	}

	pRows, err := pool.Query(ctx, `
		SELECT DISTINCT p.code
		FROM account_roles ar
		JOIN role_permissions rp ON rp.role_id = ar.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ar.account_id = $1
		ORDER BY p.code
	`, accountID)
	if err != nil {
		return nil, nil, err
	}
	defer pRows.Close()
	var perms []string
	for pRows.Next() {
		var code string
		if err := pRows.Scan(&code); err == nil {
			perms = append(perms, code)
		}
	}
	return roles, perms, nil
}
