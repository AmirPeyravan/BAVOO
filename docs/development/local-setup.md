# Local Development Setup

## Prerequisites
- Docker & Docker Compose
- Go `1.27+`
- Node.js `20+` & npm `10+`

## Quick Start

```bash
# 1. Start PostgreSQL (PostGIS), Redis, NATS JetStream, Gateway, and all 10 microservices
make dev

# 2. Run SQL migrations across all 10 isolated databases
make migrate

# 3. Seed RBAC roles/permissions, service types, fare rules, zones, and test driver
make seed

# 4. Run tests across Go services
make test

# 5. Start the React frontend (dev mode with Vite proxy to :8080)
cd frontend/bavoo-taxi-web && npm install && npm run dev
```

## Development OTP Mode
When `DEV_OTP_MODE=true` in local development:
- Requesting an OTP for any E.164 phone number (e.g. `+15550101001`) creates a real hashed challenge in `identity_db` and returns `"dev_otp": "123456"` in the `/api/v1/identity/otp/request` response (only when `APP_ENV=development` and `DEV_OTP_MODE=true`).
