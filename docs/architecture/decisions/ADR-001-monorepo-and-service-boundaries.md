# ADR-001: Monorepo and Bounded-Context Microservice Boundaries

- **Status:** Accepted
- **Date:** 2026-12-23

## Context
Bavoo Taxi requires independent deployability, clear domain ownership, and future Super App extensibility without premature operational overhead (e.g., 10 separate Git repositories or Kubernetes/Istio).

## Decision
Use a single **Monorepo** (`bavoo/`) containing 10 independently buildable Go microservices under `services/`, one modular React application under `frontend/bavoo-taxi-web/`, and a small technical-only Go module under `packages/shared-technical-libraries/`.

## Consequences
- Each service has its own `go.mod`, `Dockerfile`, `migrations/`, and `api/openapi.yaml`.
- Cross-service code sharing is restricted to technical utilities (logging, config, HTTP middleware, JWT verification, DB pool, outbox).
- Business models are never shared across services; contracts live in `contracts/`.
