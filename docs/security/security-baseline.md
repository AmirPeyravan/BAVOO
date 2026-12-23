# Security Baseline

1. **OTP Authentication:**
   - OTP codes are 6-digit cryptographically random values stored as SHA-256 hashes (`code_hash`) with `expires_at` (5 minutes) and `max_attempts` (5).
   - OTPs are **never** logged in production. In `APP_ENV=development` only, a deterministic or dev-delivery mechanism is explicitly gated behind `DEV_OTP_MODE=true`.
   - Rate-limited via Redis per phone number and IP.
2. **Tokens & Sessions:**
   - Access tokens: short-lived (15 min) RS256 JWTs signed by `identity-service` private key; verified by all services via JWKS (`/.well-known/jwks.json`).
   - Refresh tokens: opaque random tokens stored as SHA-256 hashes in `sessions` with rotation on use and immediate revocation on reuse/logout.
3. **Authorization & Ownership:**
   - Every service verifies JWT signature, expiration, and required RBAC permission.
   - Resource ownership (`ride.passenger_account_id == claims.Sub` or `ride.driver_account_id == claims.Sub`) is enforced on the server.
4. **Financial Integrity:**
   - Integer minor units (`int64`), balanced double-entry ledger, and `Idempotency-Key` on payment operations.
5. **Auditability:**
   - Privileged operational/admin actions write immutable `admin_audit_logs`.
