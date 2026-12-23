# Ride Lifecycle State Machine

Owned by `ride-service` (`ride_db`).

## 1. States

```text
REQUESTED
SEARCHING
DRIVER_ASSIGNED
DRIVER_ARRIVING
DRIVER_ARRIVED
IN_PROGRESS
COMPLETED
CANCELLED
NO_DRIVER_FOUND
```

## 2. State Transition Diagram

```mermaid
stateDiagram-v2
    [*] --> REQUESTED: Passenger requests ride
    REQUESTED --> SEARCHING: Dispatch job started
    REQUESTED --> CANCELLED: Passenger cancels

    SEARCHING --> DRIVER_ASSIGNED: Driver accepts offer
    SEARCHING --> NO_DRIVER_FOUND: Dispatch retries exhausted
    SEARCHING --> CANCELLED: Passenger cancels

    DRIVER_ASSIGNED --> DRIVER_ARRIVING: Driver en route to pickup
    DRIVER_ASSIGNED --> CANCELLED: Passenger or Driver cancels

    DRIVER_ARRIVING --> DRIVER_ARRIVED: Driver marks arrival at pickup
    DRIVER_ARRIVING --> CANCELLED: Passenger or Driver cancels

    DRIVER_ARRIVED --> IN_PROGRESS: Driver starts trip
    DRIVER_ARRIVED --> CANCELLED: Passenger/Driver/No-show cancels

    IN_PROGRESS --> COMPLETED: Driver completes trip
    IN_PROGRESS --> CANCELLED: Emergency/Admin termination

    COMPLETED --> [*]
    CANCELLED --> [*]
    NO_DRIVER_FOUND --> [*]
```

## 3. Rules

- **Backend Validation:** Every transition is validated against an explicit transition table in `ride-service/internal/domain/state_machine.go`. Invalid transitions return `409 Conflict`.
- **Audit History:** Every transition inserts an immutable row into `ride_status_history` (`from_status`, `to_status`, `actor_id`, `actor_role`, `reason`, `occurred_at`).
- **Payment Separation:** `payment_status` (`PENDING`, `AUTHORIZED`, `PAID`, `FAILED`, `REFUNDED`) is tracked independently from `status`. A ride can be `COMPLETED` while `payment_status` transitions asynchronously.
