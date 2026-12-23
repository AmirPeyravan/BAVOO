CREATE TABLE IF NOT EXISTS passenger_profiles (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL UNIQUE,
    full_name VARCHAR(120) NOT NULL DEFAULT '',
    email VARCHAR(160) NOT NULL DEFAULT '',
    default_payment_method VARCHAR(32) NOT NULL DEFAULT 'WALLET',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS passenger_preferences (
    passenger_id UUID PRIMARY KEY REFERENCES passenger_profiles(id) ON DELETE CASCADE,
    music_preference VARCHAR(64) NOT NULL DEFAULT 'no_preference',
    temperature_preference VARCHAR(64) NOT NULL DEFAULT 'no_preference',
    luggage_help BOOLEAN NOT NULL DEFAULT FALSE,
    wheelchair_accessible BOOLEAN NOT NULL DEFAULT FALSE,
    service_animal BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS emergency_contacts (
    id UUID PRIMARY KEY,
    passenger_id UUID NOT NULL REFERENCES passenger_profiles(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    phone_e164 VARCHAR(24) NOT NULL,
    relationship VARCHAR(64) NOT NULL DEFAULT 'trusted_contact',
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS saved_places (
    id UUID PRIMARY KEY,
    passenger_id UUID NOT NULL REFERENCES passenger_profiles(id) ON DELETE CASCADE,
    label VARCHAR(64) NOT NULL,
    address TEXT NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    poi_entrance_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
