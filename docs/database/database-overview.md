# Database Ownership & Architecture

Every microservice owns an isolated PostgreSQL 16 database with dedicated database credentials (`<service>_user`). Cross-database queries and cross-database foreign keys are strictly prohibited.

## 1. Database Inventory

| Service | Database | Extensions | Key Standards |
|---|---|---|---|
| `identity-service` | `identity_db` | `pgcrypto` | UUIDv7 PKs, UTC `TIMESTAMPTZ`, hashed OTPs/tokens |
| `passenger-service` | `passenger_db` | `pgcrypto` | `account_id` UUID reference (no FK to `identity_db`) |
| `driver-service` | `driver_db` | `pgcrypto` | `account_id` UUID reference, object-storage keys for docs |
| `ride-service` | `ride_db` | `pgcrypto` | `outbox_events` table for NATS JetStream publishing |
| `dispatch-service` | `dispatch_db` | `pgcrypto` | `outbox_events` + atomic offer lock constraints |
| `location-service` | `location_db` | `pgcrypto`, `postgis` | Spatial `GIST` indexes on `geography` columns; live GPS in Redis |
| `pricing-service` | `pricing_db` | `pgcrypto` | `BIGINT` minor units + `CHAR(3)` currency, immutable quote snapshots |
| `payment-wallet-service` | `payment_db` | `pgcrypto` | `BIGINT` minor units, double-entry `ledger_journals`/`ledger_entries`, `outbox_events` |
| `notification-service` | `notification_db` | `pgcrypto` | Idempotent `processed_events`, delivery logs |
| `operations-service` | `operations_db` | `pgcrypto` | Append-only `admin_audit_logs` |

## 2. Shared Standards

- **Identifiers:** UUIDv7 generated in application code (`google/uuid` v7) for time-ordered B-tree index locality.
- **Timestamps:** All timestamps use `TIMESTAMPTZ` stored in UTC.
- **Migrations:** Managed per service in `backend/services/<service>/migrations/` using sequential numbered SQL files (`0001_init.up.sql`, `0001_init.down.sql`).
- **Data Access:** SQL-first via `jackc/pgx/v5` (`pgxpool`).
