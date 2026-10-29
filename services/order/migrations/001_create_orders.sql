CREATE TABLE participations (
    id UUID PRIMARY KEY,
    campaign_id UUID NOT NULL,
    user_id UUID NOT NULL,
    status TEXT NOT NULL DEFAULT 'joined'
        CHECK (status IN (
            'joined', 'confirmed', 'cancelled', 'refunded'
        )),
    price_at_join BIGINT NOT NULL CHECK (price_at_join >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (campaign_id, user_id)
);

CREATE TABLE campaign_snapshots (
    campaign_id UUID PRIMARY KEY,
    min_participants INT NOT NULL CHECK (min_participants > 0),
    max_participants INT NOT NULL,
    deadline TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL,
    joined_count INT NOT NULL DEFAULT 0 CHECK (joined_count >= 0),

    CHECK (max_participants >= min_participants),
    CHECK (joined_count <= max_participants)
);

CREATE INDEX idx_participations_campaign_status
    ON participations (campaign_id, status);

CREATE INDEX idx_participations_user
    ON participations (user_id);