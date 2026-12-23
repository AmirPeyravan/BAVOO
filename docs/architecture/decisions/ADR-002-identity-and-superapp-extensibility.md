# ADR-002: Product-Agnostic Identity for Super App Extensibility

- **Status:** Accepted
- **Date:** 2026-12-23

## Context
Bavoo plans to launch future products (Bavoo Pay, Bavoo Shop, Bavoo Pharmacy) alongside Bavoo Taxi.

## Decision
`identity-service` owns only platform-level identity (`accounts`, `phone_identities`, `otp_challenges`, `sessions`, `oauth_clients`, `roles`, `permissions`). Product-specific profiles (`passenger_profiles`, `driver_profiles`) live in their respective domain services keyed by `account_id`. Access tokens are asymmetric JWTs (RS256/EdDSA) verified via JWKS.

## Consequences
- A single user account can hold multiple roles (`passenger`, `driver`, etc.) simultaneously.
- Future products can authenticate users with zero changes to `identity_db` schema.
