CREATE TABLE IF NOT EXISTS service_areas (
    id UUID PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    boundary GEOGRAPHY(POLYGON, 4326) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_service_areas_boundary ON service_areas USING GIST (boundary);

CREATE TABLE IF NOT EXISTS geofences (
    id UUID PRIMARY KEY,
    service_area_id UUID NOT NULL REFERENCES service_areas(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    fence_type VARCHAR(32) NOT NULL,
    polygon GEOGRAPHY(POLYGON, 4326) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_geofences_polygon ON geofences USING GIST (polygon);

CREATE TABLE IF NOT EXISTS pickup_points (
    id UUID PRIMARY KEY,
    name VARCHAR(160) NOT NULL,
    category VARCHAR(64) NOT NULL,
    address TEXT NOT NULL DEFAULT '',
    location GEOGRAPHY(POINT, 4326) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_pickup_points_loc ON pickup_points USING GIST (location);

CREATE TABLE IF NOT EXISTS poi_entrances (
    id UUID PRIMARY KEY,
    pickup_point_id UUID NOT NULL REFERENCES pickup_points(id) ON DELETE CASCADE,
    entrance_name VARCHAR(120) NOT NULL,
    location GEOGRAPHY(POINT, 4326) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_poi_entrances_loc ON poi_entrances USING GIST (location);
