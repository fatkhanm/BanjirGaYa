CREATE TABLE flood_zones (
    id         BIGSERIAL PRIMARY KEY,
    polygon    GEOMETRY(Polygon, 4326) NOT NULL,
    risk_level VARCHAR(20) NOT NULL CHECK (risk_level IN ('low', 'medium', 'high', 'very_high'))
);

CREATE INDEX idx_flood_zones_polygon ON flood_zones USING GIST (polygon);
