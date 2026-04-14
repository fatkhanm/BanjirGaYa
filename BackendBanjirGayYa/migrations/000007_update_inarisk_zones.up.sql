-- Extend inarisk_zones to store all four flood risk dimensions
-- and support upsert by stable source IDs from the ArcGIS service.

ALTER TABLE inarisk_zones
    ADD COLUMN IF NOT EXISTS risk_type  VARCHAR(20) NOT NULL DEFAULT 'risiko'
        CHECK (risk_type IN ('bahaya', 'rentan', 'risiko', 'kapasitas')),
    ADD COLUMN IF NOT EXISTS risk_class VARCHAR(30),
    ADD COLUMN IF NOT EXISTS source_id  VARCHAR(100);

-- Widen geometry from Polygon-only to any geometry (handles MultiPolygon from ArcGIS).
ALTER TABLE inarisk_zones
    ALTER COLUMN polygon TYPE GEOMETRY(Geometry, 4326) USING polygon;

-- Unique constraint for idempotent upsert (service_name:objectid).
CREATE UNIQUE INDEX IF NOT EXISTS idx_inarisk_zones_source_id
    ON inarisk_zones (source_id)
    WHERE source_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_inarisk_zones_risk_type
    ON inarisk_zones (risk_type);
