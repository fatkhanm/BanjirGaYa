CREATE TABLE usage_tracking (
    id              BIGSERIAL PRIMARY KEY,
    ip_address      INET NOT NULL,
    request_count   INTEGER NOT NULL DEFAULT 0,
    last_request_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_usage_tracking_ip ON usage_tracking (ip_address);
