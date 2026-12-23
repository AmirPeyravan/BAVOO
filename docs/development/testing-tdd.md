# Testing & TDD Standards (Bavoo Taxi)

Test-Driven Development (**Red → Green → Refactor**) is mandatory for all backend services and critical frontend flows.

## 1. The TDD Workflow

1. **Red:** Write a failing test first that specifies the exact domain rule, state transition, validation, or API contract.
2. **Green:** Write the minimal clean implementation to make the test pass.
3. **Refactor:** Remove duplication, clarify naming, and re-run tests with `-race`.

## 2. Backend Go Testing Pyramid

### A. Domain Unit Tests (`internal/domain/*_test.go`)
- **Pure, fast, zero I/O** (no DB, no Redis, no NATS).
- Use **table-driven tests** (`[]struct{ name string; ... }`) covering:
  - Happy paths
  - Boundary conditions (e.g., `int64` minor-unit rounding, minimum fare floor, OTP expiry/attempt limits)
  - Invalid state transitions (must return explicit domain errors)
  - Authorization / ownership rules

### B. Application & Port Tests (`internal/application/*_test.go`)
- Test use-case orchestration with in-memory/fake repository ports:
  - Idempotency keys (`Idempotency-Key` replay returns same result without double-charging)
  - Outbox event emission in the same logical unit of work
  - Duplicate NATS event handling (`processed_events` deduplication)

### C. HTTP Adapter Contract Tests (`internal/adapters/http/*_test.go`)
- Use `net/http/httptest` against the real router + auth middleware:
  - `401 Unauthorized` when JWT is missing/invalid
  - `403 Forbidden` when role lacks required permission or resource belongs to another `account_id`
  - `400 Bad Request` / `409 Conflict` with structured `{"error":{"code","message"}}` JSON
  - Request/response JSON field names match `api/openapi.yaml`

### D. Concurrency & Race Detection
- All Go tests in CI and local pre-push must pass with the race detector:
  ```bash
  go test -race ./...
  ```
- Concurrency-critical paths (e.g. `dispatch-service` offer acceptance, `payment-wallet-service` ledger debit/credit) must include concurrent race tests.

## 3. Database & Integration Standards

- Never mock SQL syntax bugs: integration tests against PostgreSQL/PostGIS/Redis/NATS verify real migrations (`0001_init.up.sql`), `FOR UPDATE` locks, and unique constraints.
- Every test cleans up or runs in an isolated schema/transaction.

## 4. Frontend Testing Standards

- TypeScript strict check (`tsc -b`) + production bundle (`vite build`) must pass with zero errors.
- Validate form schemas (Zod) and API DTO mapping independently of UI rendering.
- Prefer testing user-visible behavior (role routing, OTP flow, quote-to-ride state transitions) over internal component state.
