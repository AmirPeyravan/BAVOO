CREATE TABLE IF NOT EXISTS rides (
    id UUID PRIMARY KEY,
    passenger_account_id UUID NOT NULL,
    driver_account_id UUID,
    fare_quote_id UUID NOT NULL,
    service_type_code VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL,
    payment_status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    payment_method VARCHAR(32) NOT NULL DEFAULT 'WALLET',
    quoted_amount_minor BIGINT NOT NULL,
    final_amount_minor BIGINT,
    currency CHAR(3) NOT NULL DEFAULT 'USD',
    pickup_lat DOUBLE PRECISION NOT NULL,
    pickup_lng DOUBLE PRECISION NOT NULL,
    pickup_address TEXT NOT NULL,
    dropoff_lat DOUBLE PRECISION NOT NULL,
    dropoff_lng DOUBLE PRECISION NOT NULL,
    dropoff_address TEXT NOT NULL,
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_rides_passenger ON rides(passenger_account_id, requested_at DESC);
CREATE INDEX IF NOT EXISTS idx_rides_driver ON rides(driver_account_id, requested_at DESC);

CREATE TABLE IF NOT EXISTS ride_stops (
    id UUID PRIMARY KEY,
    ride_id UUID NOT NULL REFERENCES rides(id) ON DELETE CASCADE,
    sequence_no INT NOT NULL,
    lat DOUBLE PRECISION NOT NULL,
    lng DOUBLE PRECISION NOT NULL,
    address TEXT NOT NULL,
    arrived_at TIMESTAMPTZ,
    UNIQUE (ride_id, sequence_no)
);

CREATE TABLE IF NOT EXISTS ride_status_history (
    id UUID PRIMARY KEY,
    ride_id UUID NOT NULL REFERENCES rides(id) ON DELETE CASCADE,
    from_status VARCHAR(32) NOT NULL,
    to_status VARCHAR(32) NOT NULL,
    actor_account_id UUID NOT NULL,
    actor_role VARCHAR(64) NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ride_history_ride ON ride_status_history(ride_id, occurred_at ASC);

CREATE TABLE IF NOT EXISTS scheduled_ride_details (
    ride_id UUID PRIMARY KEY REFERENCES rides(id) ON DELETE CASCADE,
    scheduled_pickup_at TIMESTAMPTZ NOT NULL,
    dispatch_window_start TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS ride_feedback (
    id UUID PRIMARY KEY,
    ride_id UUID NOT NULL REFERENCES rides(id) ON DELETE CASCADE,
    rater_account_id UUID NOT NULL,
    rating INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (ride_id, rater_account_id)
);

CREATE TABLE IF NOT EXISTS outbox_events (
    id UUID PRIMARY KEY,
    event_type VARCHAR(128) NOT NULL,
    subject VARCHAR(256) NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_ride_outbox_unpub ON outbox_events(created_at) WHERE published_at IS NULL;

CREATE TABLE IF NOT EXISTS processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
