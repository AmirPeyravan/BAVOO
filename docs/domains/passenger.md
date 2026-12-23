# Passenger Domain

Owned by `passenger-service` (`passenger_db`) in coordination with `ride-service`, `pricing-service`, `location-service`, and `payment-wallet-service`.

## Core Entities
- `passenger_profiles`: Personal info (`account_id`, `full_name`, `email`, `avatar_url`, `default_payment_method`).
- `passenger_preferences`: Travel preferences (`music_preference`, `temperature_preference`, `luggage_help`, `quiet_ride`) and accessibility (`wheelchair_accessible`, `hearing_impaired`, `visual_impaired`, `service_animal`).
- `emergency_contacts`: Trusted contacts for Trip Sharing and SOS (`name`, `phone_e164`, `relationship`, `is_primary`).
- `saved_places`: Home, Work, Favorites (`label`, `address`, `latitude`, `longitude`, `poi_entrance_id`).

## Key Rules
- One `passenger_profile` per `account_id`.
- Trip Sharing generates a time-limited read-only share token for trusted contacts (never passenger pooling/carpooling).
- Passenger preferences are attached as a snapshot to ride requests so drivers see them without querying `passenger_db`.
