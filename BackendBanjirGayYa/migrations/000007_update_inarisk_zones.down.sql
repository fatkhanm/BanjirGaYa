DROP INDEX IF EXISTS idx_inarisk_zones_source_id;
DROP INDEX IF EXISTS idx_inarisk_zones_risk_type;

ALTER TABLE inarisk_zones
    DROP COLUMN IF EXISTS source_id,
    DROP COLUMN IF EXISTS risk_class,
    DROP COLUMN IF EXISTS risk_type;

ALTER TABLE inarisk_zones
    ALTER COLUMN polygon TYPE GEOMETRY(Polygon, 4326) USING ST_GeometryN(polygon, 1);
