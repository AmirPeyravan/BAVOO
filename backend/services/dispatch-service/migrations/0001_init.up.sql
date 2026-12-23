CREATE TABLE IF NOT EXISTS dispatch_jobs (
    id UUID PRIMARY KEY,
    ride_id UUID NOT NULL UNIQUE,
    service_type_code VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'SEARCHING',
    current_attempt INT NOT NULL DEFAULT 0,
    pickup_lat DOUBLE PRECISION NOT NULL,
    pickup_lng DOUBLE PRECISION NOT NULL,
    pickup_address TEXT NOT NULL,
    dropoff_lat DOUBLE PRECISION NOT NULL,
    dropoff_lng DOUBLE PRECISION NOT NULL,
    dropoff_address TEXT NOT NULL,
    estimated_fare_minor BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'USD',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS driver_offers (
    id UUID PRIMARY KEY,
    dispatch_job_id UUID NOT NULL REFERENCES dispatch_jobs(id) ON DELETE CASCADE,
    ride_id UUID NOT NULL,
    driver_account_id UUID NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    estimated_fare_minor BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'USD',
    expires_at TIMESTAMPTZ NOT NULL,
    responded_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_driver_offers_driver_status ON driver_offers(driver_account_id, status, expires_at);

CREATE TABLE IF NOT EXISTS dispatch_attempts (
    id UUID PRIMARY KEY,
    dispatch_job_id UUID NOT NULL REFERENCES dispatch_jobs(id) ON DELETE CASCADE,
    attempt_no INT NOT NULL,
    drivers_notified INT NOT NULL DEFAULT 0,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS outbox_events (
    id UUID PRIMARY KEY,
    event_type VARCHAR(128) NOT NULL,
    subject VARCHAR(256) NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_dispatch_outbox_unpub ON outbox_events(created_at) WHERE published_at IS NULL;

CREATE TABLE IF NOT EXISTS processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
