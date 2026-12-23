CREATE TABLE IF NOT EXISTS service_types (
    id UUID PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    display_name VARCHAR(64) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    max_passengers INT NOT NULL DEFAULT 4,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS fare_rules (
    id UUID PRIMARY KEY,
    service_type_id UUID NOT NULL REFERENCES service_types(id) ON DELETE CASCADE,
    currency CHAR(3) NOT NULL DEFAULT 'USD',
    base_fare_minor BIGINT NOT NULL,
    per_km_minor BIGINT NOT NULL,
    per_min_minor BIGINT NOT NULL,
    minimum_fare_minor BIGINT NOT NULL,
    service_fee_minor BIGINT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS fare_quotes (
    id UUID PRIMARY KEY,
    passenger_account_id UUID NOT NULL,
    service_type_code VARCHAR(32) NOT NULL,
    distance_meters INT NOT NULL,
    duration_seconds INT NOT NULL,
    total_amount_minor BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'USD',
    pricing_snapshot JSONB NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS fare_quote_items (
    id UUID PRIMARY KEY,
    fare_quote_id UUID NOT NULL REFERENCES fare_quotes(id) ON DELETE CASCADE,
    item_code VARCHAR(64) NOT NULL,
    label VARCHAR(120) NOT NULL,
    amount_minor BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS surge_rules (
    id UUID PRIMARY KEY,
    zone_code VARCHAR(64) NOT NULL,
    multiplier NUMERIC(4,2) NOT NULL DEFAULT 1.00,
    is_active BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS promo_codes (
    id UUID PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    discount_type VARCHAR(32) NOT NULL,
    discount_value BIGINT NOT NULL,
    valid_until TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS promo_redemptions (
    id UUID PRIMARY KEY,
    promo_code_id UUID NOT NULL REFERENCES promo_codes(id) ON DELETE CASCADE,
    account_id UUID NOT NULL,
    ride_id UUID NOT NULL,
    redeemed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
