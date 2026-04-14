CREATE TABLE flood_events (
    id         BIGSERIAL PRIMARY KEY,
    lat        DOUBLE PRECISION NOT NULL,
    lng        DOUBLE PRECISION NOT NULL,
    location   GEOMETRY(Point, 4326) GENERATED ALWAYS AS (ST_SetSRID(ST_MakePoint(lng, lat), 4326)) STORED,
    date       TIMESTAMPTZ NOT NULL,
    source     VARCHAR(20) NOT NULL CHECK (source IN ('government', 'news')),
    severity   VARCHAR(20) NOT NULL
);

CREATE INDEX idx_flood_events_location ON flood_events USING GIST (location);
CREATE INDEX idx_flood_events_date     ON flood_events (date);
