# System Overview

## 1. Purpose

Bavoo is designed as a multi-product Super App platform. **Bavoo Taxi** is the first product, composed of 10 bounded-context microservices that communicate over REST/JSON and NATS JetStream, fronted by an Nginx API Gateway and a modular React Web Application (`bavoo-taxi-web`).

## 2. High-Level Architecture

```mermaid
flowchart TB
    Client["bavoo-taxi-web (React + Vite + beUI)"]
    GW["API Gateway (Nginx :8080)"]

    Client -->|HTTPS / REST| GW

    subgraph Platform["Platform Core"]
        ID["identity-service :8081"]
        NOTIF["notification-service :8089"]
        OPS["operations-service :8090"]
    end

    subgraph Taxi["Bavoo Taxi Domain Services"]
        PAX["passenger-service :8082"]
        DRV["driver-service :8083"]
        LOC["location-service :8086"]
        PRC["pricing-service :8087"]
        RIDE["ride-service :8084"]
        DISP["dispatch-service :8085"]
        PAY["payment-wallet-service :8088"]
    end

    GW --> ID
    GW --> PAX
    GW --> DRV
    GW --> LOC
    GW --> PRC
    GW --> RIDE
    GW --> DISP
    GW --> PAY
    GW --> NOTIF
    GW --> OPS

    NATS[("NATS JetStream")]
    REDIS[("Redis")]
    PG[("PostgreSQL 16 + PostGIS\n(10 isolated DBs)")]

    Taxi <-->|Domain Events| NATS
    Platform <-->|Domain Events| NATS
    LOC <-->|Live GPS GEO| REDIS
    ID <-->|OTP / Rate Limit| REDIS
    DISP <-->|Locks / Offers| REDIS
    Platform --> PG
    Taxi --> PG
```

## 3. Super App Extensibility

Future products (e.g. Bavoo Pay, Bavoo Shop, Bavoo Pharmacy) integrate by:
1. Registering an OAuth client / application identity in `identity-service`.
2. Validating platform JWTs via `identity-service`'s public JWKS endpoint (`/.well-known/jwks.json`).
3. Adding product-specific permissions to `identity-service` RBAC without modifying `accounts` or authentication flows.
4. Subscribing to or publishing versioned domain events on NATS JetStream.
