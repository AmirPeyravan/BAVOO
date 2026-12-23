# Bavoo Domain Events Catalog (NATS JetStream)

All events use the standard envelope in `envelope.schema.json` and are published via the Transactional Outbox pattern on NATS JetStream subject `bavoo.events.<domain>.<action>.v1`.

| Event Type | Producer | Consumers | Key Payload Fields |
|---|---|---|---|
| `driver.approved.v1` | `driver-service` | `dispatch-service`, `notification-service` | `driver_id`, `account_id`, `approved_at` |
| `driver.availability.changed.v1` | `driver-service` | `location-service`, `dispatch-service` | `driver_account_id`, `availability_status` |
| `driver.location.updated.v1` | `location-service` | `dispatch-service` | `driver_account_id`, `lat`, `lng`, `recorded_at` |
| `ride.requested.v1` | `ride-service` | `dispatch-service`, `notification-service` | `ride_id`, `passenger_account_id`, `service_type_code`, `pickup_lat`, `pickup_lng`, `quoted_amount_minor`, `currency` |
| `dispatch.offer.created.v1` | `dispatch-service` | `notification-service` | `offer_id`, `ride_id`, `driver_account_id`, `expires_at` |
| `dispatch.offer.accepted.v1` | `dispatch-service` | `ride-service`, `notification-service` | `offer_id`, `ride_id`, `driver_account_id`, `accepted_at` |
| `ride.driver_assigned.v1` | `ride-service` | `notification-service` | `ride_id`, `passenger_account_id`, `driver_account_id` |
| `ride.started.v1` | `ride-service` | `notification-service`, `operations-service` | `ride_id`, `started_at` |
| `ride.completed.v1` | `ride-service` | `payment-wallet-service`, `driver-service`, `notification-service` | `ride_id`, `passenger_account_id`, `driver_account_id`, `final_amount_minor`, `currency`, `payment_method` |
| `ride.cancelled.v1` | `ride-service` | `dispatch-service`, `payment-wallet-service`, `notification-service` | `ride_id`, `cancelled_by_role`, `reason` |
| `payment.succeeded.v1` | `payment-wallet-service` | `ride-service`, `notification-service` | `payment_intent_id`, `ride_id`, `amount_minor`, `currency` |
| `payment.refunded.v1` | `payment-wallet-service` | `ride-service`, `notification-service` | `refund_id`, `ride_id`, `amount_minor`, `currency` |
