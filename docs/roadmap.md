# Implementation Roadmap

## Phase 1: Foundation & First Vertical Slice (Current)
- Monorepo structure, Docker Compose, Nginx Gateway, PostgreSQL+PostGIS, Redis, NATS JetStream
- All 10 Go microservice skeletons with `/healthz`, `/readyz`, structured logging, JWT/RBAC middleware, and SQL migrations
- End-to-end vertical slice:
  1. Passenger OTP sign-in (`identity-service`)
  2. Passenger profile retrieval/creation (`passenger-service`)
  3. Approved Driver online + live GPS (`driver-service`, `location-service`)
  4. Fare quote (`pricing-service`)
  5. Ride request (`ride-service`)
  6. Dispatch & Driver Offer accept (`dispatch-service`)
  7. Live location updates & Ride lifecycle transitions (`location-service`, `ride-service`)
  8. Payment & Commission ledger (`payment-wallet-service`)
  9. Ride history & receipt (`ride-service`, `payment-wallet-service`)
- Mobile-first React Web App (`390x844`) using `beUI` (`@beui/*`) + Operations Admin shell

## Phase 2: Extended Passenger & Driver Workflows
- Multiple stops, scheduled rides, destination change
- Promo code redemption UI
- Document upload & `driver_onboarding_agent` review UI
- In-app chat, notifications inbox, safety SOS & support ticket workflows

## Phase 3: Scale & Advanced Dispatch
- Next-ride chaining, preferred destination filters
- Dynamic surge pricing engine
- Driver settlement batch payouts
