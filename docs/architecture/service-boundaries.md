# Service Boundaries & Bounded Contexts

| Service | Port | Database | Owns | Must NOT Own |
|---|---|---|---|---|
| `identity-service` | 8081 | `identity_db` | Accounts, phone identities, OTP challenges, sessions, JWT/JWKS, OAuth clients, RBAC roles & permissions | Passenger/Driver profiles, rides, payments |
| `passenger-service` | 8082 | `passenger_db` | Passenger profile, saved places, emergency contacts, travel & accessibility preferences | Auth credentials, ride state, wallet balances |
| `driver-service` | 8083 | `driver_db` | Driver registration, onboarding applications, document metadata, vehicles, approvals, availability state, payout destinations | Auth credentials, live GPS stream, settlements |
| `ride-service` | 8084 | `ride_db` | Ride lifecycle state machine, stops, scheduled rides, ride history, feedback/ratings | Driver matching algorithm, fare calculation internals, payment ledger |
| `dispatch-service` | 8085 | `dispatch_db` | Dispatch jobs, driver offers, offer expiration, atomic offer acceptance, retry policies | Ride state machine persistence, driver document verification |
| `location-service` | 8086 | `location_db` | Service areas, geofences, POIs, exact entrances, live GPS ingestion (Redis GEO), proximity search, route/ETA abstraction | Ride lifecycle, pricing rules |
| `pricing-service` | 8087 | `pricing_db` | Service types, fare rules, reproducible fare quotes, dynamic/surge rules, promo codes & redemptions | Payment execution, wallet balances |
| `payment-wallet-service` | 8088 | `payment_db` | Internal Taxi wallet, double-entry ledger, payment intents/transactions, refunds, commissions, driver balances, settlements | Standalone Bavoo Pay / BNPL, ride state transitions |
| `notification-service` | 8089 | `notification_db` | Notification templates, SMS/push/in-app dispatch, delivery status, retries, device tokens | Business state of rides/payments |
| `operations-service` | 8090 | `operations_db` | Support tickets, safety incidents, user reports, moderation actions, admin audit logs | Direct mutations on other services' DBs |
