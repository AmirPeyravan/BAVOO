# ADR-004: Immutable Financial Ledger & Minor-Unit Integer Money

- **Status:** Accepted
- **Date:** 2026-12-23

## Context
Taxi payments, internal wallet balances, driver commissions, and settlements require strict financial accuracy and auditability.

## Decision
All monetary values are stored as `BIGINT` integer minor units (e.g., cents) paired with an explicit `CHAR(3)` ISO 4217 currency code. All balance changes are recorded as balanced double-entry `ledger_entries` inside `ledger_journals`. Corrections are made via reversal journals, never `UPDATE`/`DELETE`. All payment endpoints require an `Idempotency-Key`.

## Consequences
- Eliminates floating-point rounding bugs.
- Full financial audit trail and reconciliation support.
