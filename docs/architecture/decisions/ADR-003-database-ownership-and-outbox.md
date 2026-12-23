# ADR-003: Independent Database Ownership & Transactional Outbox

- **Status:** Accepted
- **Date:** 2026-12-23

## Context
Microservices must never share tables or use cross-database foreign keys, yet state changes (e.g., ride requested, ride completed) must reliably trigger downstream workflows.

## Decision
Each service owns an isolated PostgreSQL database with dedicated credentials. Asynchronous events use the **Transactional Outbox Pattern** persisted in the service's own DB and published to NATS JetStream.

## Consequences
- Zero distributed two-phase commits (2PC).
- At-least-once event delivery requires idempotent consumers.
