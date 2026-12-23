# Bavoo — Super App Ecosystem & Bavoo Taxi Platform

**Bavoo** is a Super Application ecosystem designed so independent products (starting with **Bavoo Taxi**, and extensible to future products such as Bavoo Pay, Bavoo Shop, and Bavoo Pharmacy) share a unified, product-agnostic Identity & Authorization foundation while keeping business domains strictly isolated.

## Current Scope: Bavoo Taxi

Bavoo Taxi is a microservices-based ride-hailing platform built with:

- **Backend:** Go (`1.27`), RESTful JSON APIs (OpenAPI 3.1), PostgreSQL + PostGIS, Redis, NATS JetStream
- **Frontend:** React, TypeScript, Vite, Tailwind CSS v4, `beUI` (`@beui/*` via shadcn registry), Motion
- **Infrastructure:** Docker, Docker Compose, Nginx API Gateway

## Repository Structure

```text
bavoo/
├── backend/
│   ├── services/               # 10 independently buildable & deployable Go microservices
│   │   ├── identity-service/       # Platform-level auth, OTP, JWT/JWKS, RBAC, OAuth clients
│   │   ├── passenger-service/      # Passenger profiles, saved places, preferences, SOS contacts
│   │   ├── driver-service/         # Driver onboarding, documents, vehicles, approval, availability
│   │   ├── ride-service/           # Ride lifecycle state machine, stops, scheduling, history
│   │   ├── dispatch-service/       # Driver discovery, offer creation, atomic accept/reject
│   │   ├── location-service/       # PostGIS zones/POIs/entrances, Redis live GPS, ETA/routing
│   │   ├── pricing-service/        # Service types, fare rules, reproducible quotes, promos
│   │   ├── payment-wallet-service/ # Cash/online payments, internal Taxi wallet, double-entry ledger
│   │   ├── notification-service/   # Templates, SMS/push/in-app delivery & retries
│   │   └── operations-service/     # Support tickets, safety incidents, moderation, audit logs
│   └── packages/
│       └── shared-technical-libraries/ # Small technical Go utilities (config, logger, http, jwt, db, outbox)
├── frontend/
│   └── bavoo-taxi-web/         # Mobile-first (390x844) Passenger/Driver + Operations workspace
├── contracts/
│   ├── openapi/                # Versioned OpenAPI 3.1 specifications
│   ├── events/                 # Versioned NATS JetStream event schemas
│   └── schemas/                # Shared JSON schemas
├── infrastructure/
│   ├── docker/                 # Postgres multi-DB init & Dockerfiles
│   ├── gateway/                # Nginx API Gateway configuration
│   └── local/                  # NATS & local dev configs
├── docs/                       # Architecture, ADRs, DB ERDs, Domains, Security, Roadmap
├── .agents/                    # Antigravity skills (beUI) & MCP configuration
├── AGENTS.md                   # Persistent engineering & architectural rules
├── docker-compose.yml
└── Makefile
```

## Quick Start (Local Development)

See [docs/development/local-setup.md](docs/development/local-setup.md) for full details.

```bash
# 1. Start infrastructure & services
make dev

# 2. Run database migrations
make migrate

# 3. Seed development data (roles, permissions, service types, zones, test driver)
make seed

# 4. Run frontend dev server (or access via Docker)
cd frontend/bavoo-taxi-web && npm install && npm run dev
```

## Key Documentation

- [AGENTS.md](AGENTS.md) — Mandatory rules for contributors and AI agents
- [System Overview](docs/architecture/system-overview.md)
- [Service Boundaries](docs/architecture/service-boundaries.md)
- [Communication & Events](docs/architecture/communication.md)
- [RBAC & Permissions Matrix](docs/domains/roles-permissions.md)
- [Ride Lifecycle State Machine](docs/domains/ride-lifecycle.md)
- [Database Ownership](docs/database/database-overview.md) & [ERDs](docs/database/erd.md)
- [Security Baseline](docs/security/security-baseline.md)
- [Feature Catalog](docs/product/feature-catalog.md)
- [Roadmap](docs/roadmap.md)
