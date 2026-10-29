CREATE TABLE campaigns (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    type TEXT NOT NULL CHECK (type IN ('purchase', 'activity')),
    creator_id UUID NOT NULL,
    min_participants INT NOT NULL CHECK (min_participants > 0),
    max_participants INT NOT NULL,
    base_price BIGINT NOT NULL CHECK (base_price >= 0),
    deadline TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'open'
        CHECK (status IN (
            'open', 'active', 'completed',
            'expired', 'cancelled'
        )),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (max_participants >= min_participants)
);

CREATE TABLE price_tiers (
    id UUID PRIMARY KEY,
    campaign_id UUID NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    min_participants INT NOT NULL CHECK (min_participants > 0),
    unit_price BIGINT NOT NULL CHECK (unit_price >= 0),

    UNIQUE (campaign_id, min_participants)
);