# Driver Domain

Owned by `driver-service` (`driver_db`).

## Core Entities
- `driver_profiles`: Professional driver profile (`account_id`, `full_name`, `license_number`, `onboarding_status`, `availability_status`, `rating_avg`, `total_rides`, `acceptance_rate`).
- `driver_applications`: Onboarding submission (`status`: `DRAFT`, `SUBMITTED`, `UNDER_REVIEW`, `APPROVED`, `REJECTED`, `SUSPENDED`).
- `driver_documents` & `vehicle_documents`: Document metadata + object-storage key (never public URLs; accessed only via signed/authorized endpoints by the owning driver or `driver_onboarding_agent`).
- `vehicles`: Make, model, year, color, plate number, service category (`standard`, `comfort`, `xl`, `eco`).
- `driver_approvals`: Immutable audit trail of onboarding decisions by `driver_onboarding_agent`.
- `driver_status_history`: Availability (`OFFLINE`, `ONLINE_AVAILABLE`, `ON_TRIP`) and eligibility transitions.
- `payout_destinations`: Verified bank/payout destination references.

## Key Rules
- Only `APPROVED` and non-suspended drivers can transition to `ONLINE_AVAILABLE`.
- Changing availability publishes `driver.availability.changed.v1` so `location-service` and `dispatch-service` update live eligibility.
