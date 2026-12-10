-- Port vm2api JEV risk audit (Content Moderation 1) log table alongside existing
-- Content Moderation 2 (content_moderation_logs) and Risk Distill (risk_distill_logs).

CREATE TABLE IF NOT EXISTS jev_moderation_logs (
    id                  BIGSERIAL PRIMARY KEY,
    request_id          VARCHAR(128) NOT NULL DEFAULT '',
    user_id             BIGINT REFERENCES users(id) ON DELETE SET NULL,
    user_email          VARCHAR(255) NOT NULL DEFAULT '',
    api_key_id          BIGINT REFERENCES api_keys(id) ON DELETE SET NULL,
    api_key_name        VARCHAR(100) NOT NULL DEFAULT '',
    group_id            BIGINT REFERENCES groups(id) ON DELETE SET NULL,
    group_name          VARCHAR(255) NOT NULL DEFAULT '',
    endpoint            VARCHAR(128) NOT NULL DEFAULT '',
    provider            VARCHAR(64) NOT NULL DEFAULT '',
    protocol            VARCHAR(64) NOT NULL DEFAULT '',
    model               VARCHAR(255) NOT NULL DEFAULT '',
    engine              VARCHAR(32) NOT NULL DEFAULT 'jev',
    mode                VARCHAR(32) NOT NULL DEFAULT '',
    action              VARCHAR(32) NOT NULL DEFAULT '',
    flagged             BOOLEAN NOT NULL DEFAULT FALSE,
    near_miss           BOOLEAN NOT NULL DEFAULT FALSE,
    hit_question_id     VARCHAR(64) NOT NULL DEFAULT '',
    hit_category        VARCHAR(64) NOT NULL DEFAULT '',
    lowest_score        DECIMAL(8, 6) NOT NULL DEFAULT 1,
    threshold           DECIMAL(8, 6) NOT NULL DEFAULT 0.5,
    question_scores     JSONB NOT NULL DEFAULT '{}'::jsonb,
    input_excerpt       TEXT NOT NULL DEFAULT '',
    evidence_quote      TEXT NOT NULL DEFAULT '',
    reason              TEXT NOT NULL DEFAULT '',
    upstream_latency_ms INT,
    key_masked          VARCHAR(64) NOT NULL DEFAULT '',
    error               TEXT NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_jev_moderation_logs_created_at
    ON jev_moderation_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_jev_moderation_logs_action_created_at
    ON jev_moderation_logs(action, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_jev_moderation_logs_flagged_created_at
    ON jev_moderation_logs(flagged, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_jev_moderation_logs_group_created_at
    ON jev_moderation_logs(group_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_jev_moderation_logs_user_created_at
    ON jev_moderation_logs(user_id, created_at DESC);
