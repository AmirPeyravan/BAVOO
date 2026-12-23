# AGENTS.md — Bavoo Engineering & Architecture Rules

These rules are mandatory for all human engineers and AI coding agents working in this repository.

## 1. Bounded Contexts & Microservice Isolation

1. **Database Ownership:** Every microservice owns its PostgreSQL database exclusively (`identity_db`, `passenger_db`, `driver_db`, `ride_db`, `dispatch_db`, `location_db`, `pricing_db`, `payment_db`, `notification_db`, `operations_db`).
2. **No Cross-Service DB Access:** Never query, join, or mutate another service's database.
3. **No Cross-Database Foreign Keys:** Reference external entities by UUID only (e.g., `account_id`, `driver_id`, `ride_id`).
4. **Explicit Contracts Only:** Services communicate synchronously via versioned REST+JSON APIs (`/api/v1/...`) and asynchronously via versioned NATS JetStream domain events (`<domain>.<action>.v1`).
5. **Thin Shared Libraries:** `backend/packages/shared-technical-libraries` must contain technical utilities only (logging, config, HTTP helpers, JWT verification, DB pool, outbox relay). Never place business domain models in shared libraries.

## 2. Go Backend Standards

- Clean separation: `internal/domain`, `internal/application`, `internal/ports`, `internal/adapters/{http,postgres,messaging}`, `internal/infrastructure`.
- Use `pgx/v5` (SQL-first) with explicit migrations in `migrations/`.
- Context propagation (`context.Context`), structured logging (`log/slog`), explicit timeouts, and graceful shutdown are mandatory.
- No business logic in HTTP handlers.
- Never use floating-point numbers (`float32`/`float64`) for monetary amounts. Always use `int64` minor units + ISO 4217 currency code.
- Financial operations must use immutable double-entry ledger records and idempotency keys.
- **TDD Mandatory (Red → Green → Refactor):** Write table-driven domain tests, HTTP contract tests (`httptest`), and idempotency/concurrency tests before or alongside implementation. All Go tests must pass with `go test -race ./...`. See `docs/development/testing-tdd.md`.

## 3. Security Rules

- Never log OTPs, tokens, secrets, or raw credentials.
- Never trust `user_id`, `account_id`, or `roles` from client request bodies without verifying the signed JWT and enforcing server-side RBAC + resource ownership.
- Super Admin and sensitive operational actions must emit an `admin_audit_logs` record.

## 4. Frontend & beUI Rules

- English-first, LTR Web Application (`frontend/bavoo-taxi-web`).
- Passenger and Driver interfaces must maintain mobile proportions (`max-width: 430px`, reference `390x844`, centered on desktop). Operations/Admin uses a responsive workspace layout.
- Use `@beui/*` components from the public beUI registry via `npx shadcn@latest add @beui/<slug>`. Do not use Pro components or invent beUI component names.
- Respect `prefers-reduced-motion`.

## 5. Product Scope Guardrails

- Focus exclusively on **Bavoo Taxi**. Do not implement Bavoo Pay (standalone), BNPL, Bavoo Shop, Pharmacy, Food Delivery, or Carpooling.
