-- Key Risk Patrol schema (consolidated from ranxi2001 333/334/336/342).
-- Independent security metadata: never stores API key plaintext or prompt bodies.

CREATE TABLE IF NOT EXISTS key_risk_control (
    singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton),
    config JSONB NOT NULL DEFAULT '{"ips_per_key":2}',
    last_scan_at TIMESTAMPTZ,
    last_error TEXT NOT NULL DEFAULT ''
);

INSERT INTO key_risk_control (singleton, config)
VALUES (TRUE, '{"ips_per_key":2}')
ON CONFLICT (singleton) DO NOTHING;

CREATE TABLE IF NOT EXISTS key_risk_events (
    id BIGSERIAL PRIMARY KEY,
    rule TEXT NOT NULL,
    subject TEXT NOT NULL,
    evidence JSONB NOT NULL,
    state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'ignored', 'resolved')),
    first_seen TIMESTAMPTZ NOT NULL,
    last_seen TIMESTAMPTZ NOT NULL,
    actor_id BIGINT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    generation BIGINT NOT NULL DEFAULT 1,
    UNIQUE (rule, subject)
);

CREATE INDEX IF NOT EXISTS key_risk_events_latest
    ON key_risk_events (last_seen DESC, id DESC);

CREATE TABLE IF NOT EXISTS key_risk_outbox (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('age', 'risk')),
    bucket BIGINT NOT NULL,
    state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'sending', 'sent', 'failed', 'uncertain', 'skipped')),
    manual BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    attempts INTEGER NOT NULL DEFAULT 0,
    available_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, kind, bucket)
);

CREATE INDEX IF NOT EXISTS key_risk_outbox_pending
    ON key_risk_outbox (available_at)
    WHERE state = 'pending';

CREATE TABLE IF NOT EXISTS key_risk_outbox_items (
    outbox_id BIGINT NOT NULL REFERENCES key_risk_outbox (id) ON DELETE CASCADE,
    event_id BIGINT NOT NULL,
    generation BIGINT NOT NULL,
    key_id BIGINT NOT NULL,
    evidence JSONB NOT NULL,
    PRIMARY KEY (outbox_id, event_id, generation, key_id)
);

CREATE TABLE IF NOT EXISTS key_risk_recipients (
    event_id BIGINT NOT NULL REFERENCES key_risk_events (id) ON DELETE CASCADE,
    generation BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    key_ids BIGINT[] NOT NULL,
    acknowledged_at TIMESTAMPTZ,
    acknowledgement JSONB,
    PRIMARY KEY (event_id, generation, user_id)
);

CREATE INDEX IF NOT EXISTS key_risk_recipients_user
    ON key_risk_recipients (user_id, event_id DESC);

CREATE TABLE IF NOT EXISTS key_risk_deliveries (
    outbox_id BIGINT NOT NULL,
    event_id BIGINT NOT NULL,
    generation BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    key_ids BIGINT[] NOT NULL,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    message_version INTEGER NOT NULL DEFAULT 1,
    state TEXT NOT NULL DEFAULT 'sending' CHECK (state IN ('sending', 'sent', 'uncertain')),
    PRIMARY KEY (outbox_id, event_id, generation, user_id),
    FOREIGN KEY (event_id, generation, user_id) REFERENCES key_risk_recipients (event_id, generation, user_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS key_risk_deliveries_recipient
    ON key_risk_deliveries (event_id, generation, user_id);

CREATE INDEX IF NOT EXISTS key_risk_deliveries_user_time
    ON key_risk_deliveries (user_id, attempted_at DESC);
