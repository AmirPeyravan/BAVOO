# OpenAPI Specifications

Each microservice owns its versioned OpenAPI 3.1 contract under `backend/services/<service>/api/openapi.yaml`.
Consolidated gateway routes are exposed under `/api/v1/<domain>/*`:

- `/api/v1/identity/*` -> `identity-service:8081`
- `/api/v1/passengers/*` -> `passenger-service:8082`
- `/api/v1/drivers/*` -> `driver-service:8083`
- `/api/v1/rides/*` -> `ride-service:8084`
- `/api/v1/dispatch/*` -> `dispatch-service:8085`
- `/api/v1/locations/*` -> `location-service:8086`
- `/api/v1/pricing/*` -> `pricing-service:8087`
- `/api/v1/payments/*` -> `payment-wallet-service:8088`
- `/api/v1/notifications/*` -> `notification-service:8089`
- `/api/v1/operations/*` -> `operations-service:8090`
