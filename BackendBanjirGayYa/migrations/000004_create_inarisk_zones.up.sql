CREATE TABLE inarisk_zones (
    id         BIGSERIAL PRIMARY KEY,
    polygon    GEOMETRY(Polygon, 4326) NOT NULL,
    risk_score DOUBLE PRECISION NOT NULL CHECK (risk_score >= 0 AND risk_score <= 100)
);

CREATE INDEX idx_inarisk_zones_polygon ON inarisk_zones USING GIST (polygon);
