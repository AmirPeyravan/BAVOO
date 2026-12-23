# Inter-Service Communication

## 1. Synchronous Communication (REST + JSON)

- All services expose versioned REST APIs under `/api/v1/...`.
- Every service exposes `/healthz` (liveness) and `/readyz` (readiness, verifying DB/Redis/NATS connectivity).
- All requests carry `X-Request-Id` (generated at the gateway if absent) for distributed tracing in structured `slog` logs.
- Internal service-to-service synchronous calls (e.g., `ride-service` verifying a quote with `pricing-service`, or `dispatch-service` querying `location-service` for nearby drivers) use explicit HTTP clients with strict timeouts (`3s`–`5s`) and forward `X-Request-Id`.

## 2. Asynchronous Communication (NATS JetStream)

Domain events are published using the **Transactional Outbox Pattern**:
1. The service writes domain state changes + an `outbox_events` row in the **same PostgreSQL transaction**.
2. A background outbox relay polls `outbox_events` (`published_at IS NULL`) and publishes to NATS JetStream with `Nats-Msg-Id` set to `event_id` for broker-level deduplication.
3. Consumers track processed `event_id`s (idempotent consumer pattern) so at-least-once delivery never causes duplicate side effects.

### Event Envelope (`contracts/events/envelope.schema.json`)

```json
{
  "event_id": "0194...",
  "event_type": "ride.requested.v1",
  "occurred_at": "2026-12-23T12:00:00Z",
  "correlation_id": "req-123",
  "producer": "ride-service",
  "version": "1.0",
  "payload": {}
}
```

### Core Event Flows (Vertical Slice & Beyond)

| Event | Producer | Consumers |
|---|---|---|
| `driver.approved.v1` | `driver-service` | `notification-service`, `dispatch-service` |
| `driver.availability.changed.v1` | `driver-service` | `location-service`, `dispatch-service` |
| `driver.location.updated.v1` | `location-service` | `dispatch-service` (optional stream) |
| `ride.requested.v1` | `ride-service` | `dispatch-service`, `notification-service` |
| `dispatch.offer.created.v1` | `dispatch-service` | `notification-service` |
| `dispatch.offer.accepted.v1` | `dispatch-service` | `ride-service`, `notification-service` |
| `ride.driver_assigned.v1` | `ride-service` | `notification-service` |
| `ride.started.v1` | `ride-service` | `notification-service`, `operations-service` |
| `ride.completed.v1` | `ride-service` | `payment-wallet-service`, `driver-service`, `notification-service` |
| `ride.cancelled.v1` | `ride-service` | `dispatch-service`, `payment-wallet-service`, `notification-service` |
| `payment.succeeded.v1` | `payment-wallet-service` | `ride-service`, `notification-service` |
| `payment.refunded.v1` | `payment-wallet-service` | `ride-service`, `notification-service` |
