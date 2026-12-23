# Entity Relationship Diagrams (All 10 Databases)

## 1. `identity_db`

```mermaid
erDiagram
    accounts ||--o{ phone_identities : has
    accounts ||--o{ sessions : owns
    accounts ||--o{ account_roles : assigned
    roles ||--o{ account_roles : granted_to
    roles ||--o{ role_permissions : includes
    permissions ||--o{ role_permissions : bound_to

    accounts {
        uuid id PK
        varchar status "ACTIVE, SUSPENDED, DELETED"
        timestamptz created_at
        timestamptz updated_at
    }
    phone_identities {
        uuid id PK
        uuid account_id FK
        varchar phone_e164 UK
        boolean is_verified
        timestamptz verified_at
    }
    otp_challenges {
        uuid id PK
        varchar phone_e164
        varchar code_hash
        int attempts
        int max_attempts
        timestamptz expires_at
        timestamptz consumed_at
        timestamptz created_at
    }
    sessions {
        uuid id PK
        uuid account_id FK
        varchar refresh_token_hash UK
        varchar user_agent
        varchar ip_address
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }
    oauth_clients {
        uuid id PK
        varchar client_id UK
        varchar product_name
        varchar secret_hash
        text_arr allowed_scopes
        timestamptz created_at
    }
    roles {
        uuid id PK
        varchar name UK
        varchar description
    }
    permissions {
        uuid id PK
        varchar code UK
        varchar description
    }
    account_roles {
        uuid account_id PK,FK
        uuid role_id PK,FK
        timestamptz granted_at
        uuid granted_by
    }
    role_permissions {
        uuid role_id PK,FK
        uuid permission_id PK,FK
    }
```

## 2. `passenger_db`

```mermaid
erDiagram
    passenger_profiles ||--o| passenger_preferences : configures
    passenger_profiles ||--o{ emergency_contacts : has
    passenger_profiles ||--o{ saved_places : saves

    passenger_profiles {
        uuid id PK
        uuid account_id UK
        varchar full_name
        varchar email
        varchar default_payment_method
        timestamptz created_at
        timestamptz updated_at
    }
    passenger_preferences {
        uuid passenger_id PK,FK
        varchar music_preference
        varchar temperature_preference
        boolean luggage_help
        boolean wheelchair_accessible
        boolean service_animal
        timestamptz updated_at
    }
    emergency_contacts {
        uuid id PK
        uuid passenger_id FK
        varchar name
        varchar phone_e164
        varchar relationship
        boolean is_primary
    }
    saved_places {
        uuid id PK
        uuid passenger_id FK
        varchar label
        varchar address
        double precision latitude
        double precision longitude
        uuid poi_entrance_id
    }
```

## 3. `driver_db`

```mermaid
erDiagram
    driver_profiles ||--o{ driver_applications : submits
    driver_profiles ||--o{ driver_documents : uploads
    driver_profiles ||--o{ vehicles : operates
    vehicles ||--o{ vehicle_documents : has
    driver_applications ||--o{ driver_approvals : reviewed_by
    driver_profiles ||--o{ driver_status_history : logs
    driver_profiles ||--o{ payout_destinations : receives_via

    driver_profiles {
        uuid id PK
        uuid account_id UK
        varchar full_name
        varchar phone_e164
        varchar onboarding_status "PENDING, APPROVED, REJECTED, SUSPENDED"
        varchar availability_status "OFFLINE, ONLINE_AVAILABLE, ON_TRIP"
        numeric rating_avg
        int total_rides
        timestamptz created_at
        timestamptz updated_at
    }
    vehicles {
        uuid id PK
        uuid driver_id FK
        varchar service_type_code
        varchar make
        varchar model
        int model_year
        varchar color
        varchar plate_number UK
        boolean is_active
    }
    driver_applications {
        uuid id PK
        uuid driver_id FK
        varchar status
        timestamptz submitted_at
    }
    driver_documents {
        uuid id PK
        uuid driver_id FK
        varchar doc_type
        varchar storage_key
        varchar verification_status
        timestamptz expires_at
    }
    vehicle_documents {
        uuid id PK
        uuid vehicle_id FK
        varchar doc_type
        varchar storage_key
        varchar verification_status
    }
    driver_approvals {
        uuid id PK
        uuid application_id FK
        uuid reviewer_account_id
        varchar decision
        text notes
        timestamptz decided_at
    }
    driver_status_history {
        uuid id PK
        uuid driver_id FK
        varchar from_status
        varchar to_status
        timestamptz changed_at
    }
    payout_destinations {
        uuid id PK
        uuid driver_id FK
        varchar provider
        varchar account_mask
        boolean is_verified
    }
```

## 4. `ride_db`

```mermaid
erDiagram
    rides ||--o{ ride_stops : includes
    rides ||--o{ ride_status_history : records
    rides ||--o| scheduled_ride_details : schedules
    rides ||--o{ ride_feedback : receives

    rides {
        uuid id PK
        uuid passenger_account_id
        uuid driver_account_id
        uuid fare_quote_id
        varchar service_type_code
        varchar status
        varchar payment_status
        varchar payment_method
        bigint quoted_amount_minor
        bigint final_amount_minor
        char currency
        double precision pickup_lat
        double precision pickup_lng
        text pickup_address
        double precision dropoff_lat
        double precision dropoff_lng
        text dropoff_address
        timestamptz requested_at
        timestamptz completed_at
    }
    ride_stops {
        uuid id PK
        uuid ride_id FK
        int sequence_no
        double precision lat
        double precision lng
        text address
        timestamptz arrived_at
    }
    ride_status_history {
        uuid id PK
        uuid ride_id FK
        varchar from_status
        varchar to_status
        uuid actor_account_id
        varchar actor_role
        text reason
        timestamptz occurred_at
    }
    scheduled_ride_details {
        uuid ride_id PK,FK
        timestamptz scheduled_pickup_at
        timestamptz dispatch_window_start
    }
    ride_feedback {
        uuid id PK
        uuid ride_id FK
        uuid rater_account_id
        int rating
        text comment
        timestamptz created_at
    }
```

## 5. `dispatch_db`

```mermaid
erDiagram
    dispatch_jobs ||--o{ driver_offers : creates
    dispatch_jobs ||--o{ dispatch_attempts : logs

    dispatch_jobs {
        uuid id PK
        uuid ride_id UK
        varchar service_type_code
        varchar status "SEARCHING, ASSIGNED, EXHAUSTED, CANCELLED"
        int current_attempt
        timestamptz created_at
        timestamptz updated_at
    }
    driver_offers {
        uuid id PK
        uuid dispatch_job_id FK
        uuid ride_id
        uuid driver_account_id
        varchar status "PENDING, ACCEPTED, REJECTED, EXPIRED, SUPERSEDED"
        bigint estimated_fare_minor
        char currency
        timestamptz expires_at
        timestamptz responded_at
        timestamptz created_at
    }
    dispatch_attempts {
        uuid id PK
        uuid dispatch_job_id FK
        int attempt_no
        int drivers_notified
        timestamptz attempted_at
    }
```

## 6. `location_db` (PostGIS)

```mermaid
erDiagram
    service_areas ||--o{ geofences : contains
    pickup_points ||--o{ poi_entrances : has

    service_areas {
        uuid id PK
        varchar code UK
        varchar name
        geography boundary
        boolean is_active
    }
    geofences {
        uuid id PK
        uuid service_area_id FK
        varchar name
        varchar fence_type
        geography polygon
    }
    pickup_points {
        uuid id PK
        varchar name
        varchar category
        geography location
    }
    poi_entrances {
        uuid id PK
        uuid pickup_point_id FK
        varchar entrance_name
        geography location
    }
```

## 7. `pricing_db`

```mermaid
erDiagram
    service_types ||--o{ fare_rules : priced_by
    fare_quotes ||--o{ fare_quote_items : breaks_down
    promo_codes ||--o{ promo_redemptions : redeemed_in

    service_types {
        uuid id PK
        varchar code UK
        varchar display_name
        int max_passengers
        boolean is_active
    }
    fare_rules {
        uuid id PK
        uuid service_type_id FK
        char currency
        bigint base_fare_minor
        bigint per_km_minor
        bigint per_min_minor
        bigint minimum_fare_minor
        bigint service_fee_minor
        boolean is_active
    }
    fare_quotes {
        uuid id PK
        uuid passenger_account_id
        varchar service_type_code
        int distance_meters
        int duration_seconds
        bigint total_amount_minor
        char currency
        jsonb pricing_snapshot
        timestamptz expires_at
        timestamptz created_at
    }
    fare_quote_items {
        uuid id PK
        uuid fare_quote_id FK
        varchar item_code
        varchar label
        bigint amount_minor
    }
    surge_rules {
        uuid id PK
        varchar zone_code
        numeric multiplier
        boolean is_active
    }
    promo_codes {
        uuid id PK
        varchar code UK
        varchar discount_type
        bigint discount_value
        timestamptz valid_until
    }
    promo_redemptions {
        uuid id PK
        uuid promo_code_id FK
        uuid account_id
        uuid ride_id
        timestamptz redeemed_at
    }
```

## 8. `payment_db`

```mermaid
erDiagram
    wallet_accounts ||--o{ ledger_entries : posts
    ledger_journals ||--o{ ledger_entries : contains
    payment_intents ||--o{ payment_transactions : executes
    payment_transactions ||--o{ refunds : reverses
    settlement_batches ||--o{ settlement_items : includes

    wallet_accounts {
        uuid id PK
        uuid owner_account_id
        varchar owner_type "PASSENGER, DRIVER, PLATFORM"
        char currency
        bigint balance_minor
        timestamptz updated_at
    }
    ledger_journals {
        uuid id PK
        varchar reference_type
        uuid reference_id
        varchar idempotency_key UK
        text description
        timestamptz created_at
    }
    ledger_entries {
        uuid id PK
        uuid journal_id FK
        uuid wallet_account_id FK
        varchar direction "DEBIT, CREDIT"
        bigint amount_minor
        char currency
        timestamptz created_at
    }
    payment_intents {
        uuid id PK
        uuid ride_id UK
        uuid payer_account_id
        varchar payment_method "CASH, WALLET, CARD_SANDBOX"
        bigint amount_minor
        char currency
        varchar status
        varchar idempotency_key UK
        timestamptz created_at
    }
    payment_transactions {
        uuid id PK
        uuid payment_intent_id FK
        varchar provider
        varchar provider_tx_ref
        bigint amount_minor
        char currency
        varchar status
        timestamptz created_at
    }
    refunds {
        uuid id PK
        uuid payment_transaction_id FK
        bigint amount_minor
        varchar reason
        varchar status
        timestamptz created_at
    }
    commissions {
        uuid id PK
        uuid ride_id UK
        uuid driver_account_id
        bigint gross_amount_minor
        bigint commission_minor
        bigint net_driver_minor
        char currency
        timestamptz created_at
    }
    driver_balances {
        uuid driver_account_id PK
        char currency
        bigint available_minor
        bigint pending_minor
        timestamptz updated_at
    }
    settlement_batches {
        uuid id PK
        varchar status
        timestamptz created_at
    }
    settlement_items {
        uuid id PK
        uuid batch_id FK
        uuid driver_account_id
        bigint amount_minor
        char currency
    }
```

## 9. `notification_db`

```mermaid
erDiagram
    notification_templates ||--o{ notifications : renders
    notifications ||--o{ notification_deliveries : tracks

    notification_templates {
        uuid id PK
        varchar code UK
        varchar channel
        text body_template
    }
    notifications {
        uuid id PK
        uuid recipient_account_id
        varchar channel
        varchar title
        text body
        jsonb metadata
        timestamptz read_at
        timestamptz created_at
    }
    notification_deliveries {
        uuid id PK
        uuid notification_id FK
        varchar status
        int attempt_count
        text last_error
        timestamptz updated_at
    }
    device_tokens {
        uuid id PK
        uuid account_id
        varchar platform
        varchar token UK
    }
```

## 10. `operations_db`

```mermaid
erDiagram
    support_tickets ||--o{ support_messages : contains
    safety_incidents ||--o{ incident_actions : logs

    support_tickets {
        uuid id PK
        uuid reporter_account_id
        uuid ride_id
        varchar category
        varchar status
        timestamptz created_at
    }
    support_messages {
        uuid id PK
        uuid ticket_id FK
        uuid sender_account_id
        text body
        timestamptz created_at
    }
    safety_incidents {
        uuid id PK
        uuid ride_id
        uuid reporter_account_id
        varchar severity
        varchar status
        text summary
        timestamptz created_at
    }
    incident_actions {
        uuid id PK
        uuid incident_id FK
        uuid actor_account_id
        text action_taken
        timestamptz created_at
    }
    user_reports {
        uuid id PK
        uuid reporter_account_id
        uuid target_account_id
        text reason
        timestamptz created_at
    }
    moderation_actions {
        uuid id PK
        uuid target_account_id
        uuid moderator_account_id
        varchar action_type
        text reason
        timestamptz created_at
    }
    admin_audit_logs {
        uuid id PK
        uuid actor_account_id
        varchar actor_role
        varchar action
        varchar target_type
        uuid target_id
        jsonb metadata
        timestamptz created_at
    }
```
