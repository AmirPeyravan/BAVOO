# ADR-005: PostGIS for Persistent Geospatial & Redis for Ephemeral Live GPS

- **Status:** Accepted
- **Date:** 2026-12-23

## Context
High-frequency driver GPS pings (every 3–5 seconds) would bloat PostgreSQL if stored permanently without retention, whereas service zones, geofences, and POI entrances require durable spatial indexing.

## Decision
`location-service` uses **PostGIS** (`location_db`) for `service_areas`, `geofences`, `pickup_points`, and `poi_entrances`, and **Redis GEO + TTL hashes** for live driver coordinates and availability presence.

## Consequences
- Sub-millisecond proximity queries (`GEOSEARCH`) for dispatch.
- Automatic expiration of stale driver locations via Redis TTL.
