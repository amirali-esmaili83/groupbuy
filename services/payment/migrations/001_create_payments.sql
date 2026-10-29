CREATE TABLE payments (
    id UUID PRIMARY KEY,
    participation_id UUID NOT NULL UNIQUE,
    user_id UUID NOT NULL,
    amount BIGINT NOT NULL CHECK (amount >= 0),
    status TEXT NOT NULL DEFAULT 'held'
        CHECK (status IN ('held', 'captured', 'refunded')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_user
    ON payments (user_id);