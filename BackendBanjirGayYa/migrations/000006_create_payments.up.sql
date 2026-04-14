CREATE TABLE payments (
    id         BIGSERIAL PRIMARY KEY,
    session_id VARCHAR(100) NOT NULL,
    amount     BIGINT NOT NULL,
    status     VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'failed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_payments_session_id ON payments (session_id);
CREATE INDEX idx_payments_status ON payments (status);
