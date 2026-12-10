-- Restore original content moderation, group security policy, and usage-policy
-- schema retired by migrations 950/952, while keeping every runtime switch OFF
-- by default until an administrator explicitly enables it.

INSERT INTO settings (key, value, updated_at)
VALUES ('risk_control_enabled', 'false', NOW())
ON CONFLICT (key) DO NOTHING;

INSERT INTO settings (key, value, updated_at)
VALUES ('usage_policy_config', '{"enabled":false,"auto_ban_enabled":true,"ban_threshold":1}', NOW())
ON CONFLICT (key) DO NOTHING;

INSERT INTO settings (key, value, updated_at)
VALUES ('risk_distill_config', '{"enabled":false,"mode":"enforce","distill_enabled":true,"hard_policy_enabled":true,"include_system":true,"record_logs":true}', NOW())
ON CONFLICT (key) DO NOTHING;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS usage_policy_unban_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_users_usage_policy_unban_at
    ON users (usage_policy_unban_at)
    WHERE deleted_at IS NULL
      AND usage_policy_unban_at IS NOT NULL;

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS security_policy_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS security_policy_mode VARCHAR(20) NOT NULL DEFAULT 'block_session',
    ADD COLUMN IF NOT EXISTS security_policy_email_enabled BOOLEAN NOT NULL DEFAULT TRUE;

CREATE TABLE IF NOT EXISTS content_moderation_logs (
    id                        BIGSERIAL PRIMARY KEY,
    request_id                VARCHAR(128) NOT NULL DEFAULT '',
    user_id                   BIGINT REFERENCES users(id) ON DELETE SET NULL,
    user_email                VARCHAR(320) NOT NULL DEFAULT '',
    api_key_id                BIGINT REFERENCES api_keys(id) ON DELETE SET NULL,
    api_key_name              VARCHAR(255) NOT NULL DEFAULT '',
    group_id                  BIGINT REFERENCES groups(id) ON DELETE SET NULL,
    group_name                VARCHAR(255) NOT NULL DEFAULT '',
    endpoint                  VARCHAR(128) NOT NULL DEFAULT '',
    provider                  VARCHAR(64) NOT NULL DEFAULT '',
    model                     VARCHAR(255) NOT NULL DEFAULT '',
    mode                      VARCHAR(32) NOT NULL DEFAULT '',
    action                    VARCHAR(32) NOT NULL DEFAULT '',
    flagged                   BOOLEAN NOT NULL DEFAULT FALSE,
    highest_category          VARCHAR(64) NOT NULL DEFAULT '',
    highest_score             DECIMAL(8, 6) NOT NULL DEFAULT 0,
    category_scores           JSONB NOT NULL DEFAULT '{}'::jsonb,
    threshold_snapshot        JSONB NOT NULL DEFAULT '{}'::jsonb,
    input_excerpt             TEXT NOT NULL DEFAULT '',
    upstream_latency_ms       INT,
    error                     TEXT NOT NULL DEFAULT '',
    violation_count           INT NOT NULL DEFAULT 0,
    auto_banned               BOOLEAN NOT NULL DEFAULT FALSE,
    email_sent                BOOLEAN NOT NULL DEFAULT FALSE,
    queue_delay_ms            INT,
    matched_keyword           VARCHAR(255) NOT NULL DEFAULT '',
    protocol                  VARCHAR(64) NOT NULL DEFAULT '',
    transport                 VARCHAR(32) NOT NULL DEFAULT 'http',
    request_stage             VARCHAR(64) NOT NULL DEFAULT 'http',
    request_target            TEXT NOT NULL DEFAULT '',
    input_hash                VARCHAR(64) NOT NULL DEFAULT '',
    archive_id                UUID,
    archive_version           INTEGER,
    archive_key_id            VARCHAR(128) NOT NULL DEFAULT '',
    archive_plaintext_sha256  BYTEA,
    archive_plaintext_bytes   BIGINT NOT NULL DEFAULT 0,
    archive_status            VARCHAR(32) NOT NULL DEFAULT 'none',
    archive_incomplete        BOOLEAN NOT NULL DEFAULT FALSE,
    archive_content_lost      BOOLEAN NOT NULL DEFAULT FALSE,
    archive_deleted_at        TIMESTAMPTZ,
    disposition_status        VARCHAR(32) NOT NULL DEFAULT 'none',
    disposition_target        VARCHAR(32) NOT NULL DEFAULT '',
    disposition_transitioned  BOOLEAN NOT NULL DEFAULT FALSE,
    email_delivery_status     VARCHAR(16) NOT NULL DEFAULT 'none',
    email_delivery_claimed_at TIMESTAMPTZ,
    legacy_source_job_id      BIGINT,
    legacy_status             VARCHAR(32) NOT NULL DEFAULT '',
    legacy_event_count        INTEGER NOT NULL DEFAULT 0,
    legacy_metadata           JSONB NOT NULL DEFAULT '{}'::jsonb,
    cache_hit                 BOOLEAN NOT NULL DEFAULT FALSE,
    decision_source           VARCHAR(64) NOT NULL DEFAULT '',
    source_log_id             BIGINT,
    replay_of_input_hash      VARCHAR(128) NOT NULL DEFAULT '',
    fragment_role             VARCHAR(32) NOT NULL DEFAULT '',
    fragment_kind             VARCHAR(64) NOT NULL DEFAULT '',
    context_class             VARCHAR(32) NOT NULL DEFAULT '',
    fragment_path             VARCHAR(512) NOT NULL DEFAULT '',
    cache_namespace           VARCHAR(192) NOT NULL DEFAULT '',
    policy_version            VARCHAR(64) NOT NULL DEFAULT '',
    model_profile             VARCHAR(64) NOT NULL DEFAULT '',
    prompt_version            VARCHAR(64) NOT NULL DEFAULT '',
    evidence_policy_version   VARCHAR(64) NOT NULL DEFAULT '',
    keyword_tier              VARCHAR(32) NOT NULL DEFAULT '',
    keyword_rule_id           VARCHAR(64) NOT NULL DEFAULT '',
    evidence_mode             VARCHAR(32) NOT NULL DEFAULT '',
    evidence_truncated        BOOLEAN NOT NULL DEFAULT FALSE,
    evidence_windows          JSONB NOT NULL DEFAULT '[]'::jsonb,
    parser_status             VARCHAR(32) NOT NULL DEFAULT '',
    deepseek_confidence       DECIMAL(6, 5),
    deepseek_category         VARCHAR(64) NOT NULL DEFAULT '',
    deepseek_reason           VARCHAR(128) NOT NULL DEFAULT '',
    review_outcome            VARCHAR(32) NOT NULL DEFAULT '',
    reviewer_disagreement     BOOLEAN NOT NULL DEFAULT FALSE,
    review_attempts           JSONB NOT NULL DEFAULT '[]'::jsonb,
    engine_meta               JSONB,
    overturned                BOOLEAN NOT NULL DEFAULT FALSE,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'content_moderation_logs'::regclass
          AND conname = 'content_moderation_logs_email_delivery_status_check'
    ) THEN
        ALTER TABLE content_moderation_logs
            ADD CONSTRAINT content_moderation_logs_email_delivery_status_check
            CHECK (email_delivery_status IN ('none', 'claimed', 'sent', 'failed'));
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'content_moderation_logs'::regclass
          AND conname = 'content_moderation_logs_evidence_windows_array'
    ) THEN
        ALTER TABLE content_moderation_logs
            ADD CONSTRAINT content_moderation_logs_evidence_windows_array
            CHECK (jsonb_typeof(evidence_windows) = 'array') NOT VALID;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'content_moderation_logs'::regclass
          AND conname = 'content_moderation_logs_deepseek_confidence_range'
    ) THEN
        ALTER TABLE content_moderation_logs
            ADD CONSTRAINT content_moderation_logs_deepseek_confidence_range
            CHECK (deepseek_confidence >= 0 AND deepseek_confidence <= 1) NOT VALID;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'content_moderation_logs'::regclass
          AND conname = 'content_moderation_logs_review_attempts_array'
    ) THEN
        ALTER TABLE content_moderation_logs
            ADD CONSTRAINT content_moderation_logs_review_attempts_array
            CHECK (jsonb_typeof(review_attempts) = 'array') NOT VALID;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_created_at
    ON content_moderation_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_group_created_at
    ON content_moderation_logs(group_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_flagged_created_at
    ON content_moderation_logs(flagged, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_user_created_at
    ON content_moderation_logs(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_api_key_created_at
    ON content_moderation_logs(api_key_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_endpoint_created_at
    ON content_moderation_logs(endpoint, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_action_created_at
    ON content_moderation_logs(action, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_content_moderation_logs_archive_id
    ON content_moderation_logs(archive_id) WHERE archive_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_content_moderation_logs_legacy_source_job
    ON content_moderation_logs(legacy_source_job_id) WHERE legacy_source_job_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_archive_status
    ON content_moderation_logs(archive_status, created_at DESC)
    WHERE archive_status <> 'none';
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_source_log_id
    ON content_moderation_logs(source_log_id) WHERE source_log_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_replay_hash
    ON content_moderation_logs(replay_of_input_hash) WHERE replay_of_input_hash <> '';
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_context_profile
    ON content_moderation_logs(context_class, model_profile, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_decision_source
    ON content_moderation_logs(decision_source, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_content_moderation_logs_review_outcome
    ON content_moderation_logs(review_outcome, created_at DESC)
    WHERE review_outcome <> '';

CREATE TABLE IF NOT EXISTS content_moderation_log_chunks (
    log_id          BIGINT NOT NULL REFERENCES content_moderation_logs(id) ON DELETE CASCADE,
    archive_id      UUID NOT NULL,
    chunk_index     INTEGER NOT NULL,
    chunk_total     INTEGER NOT NULL,
    nonce           BYTEA NOT NULL,
    ciphertext      BYTEA NOT NULL,
    plaintext_bytes INTEGER NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (log_id, chunk_index),
    UNIQUE (archive_id, chunk_index),
    CHECK (chunk_index >= 0),
    CHECK (chunk_total > 0),
    CHECK (chunk_index < chunk_total),
    CHECK (octet_length(nonce) = 24),
    CHECK (plaintext_bytes >= 0)
);

CREATE INDEX IF NOT EXISTS idx_content_moderation_log_chunks_archive
    ON content_moderation_log_chunks(archive_id, chunk_index);

CREATE TABLE IF NOT EXISTS content_moderation_archive_access_audits (
    id            BIGSERIAL PRIMARY KEY,
    log_id        BIGINT NOT NULL REFERENCES content_moderation_logs(id),
    archive_id    UUID,
    actor_user_id BIGINT REFERENCES users(id),
    action        VARCHAR(32) NOT NULL,
    request_id    VARCHAR(255) NOT NULL DEFAULT '',
    result        VARCHAR(32) NOT NULL,
    bytes_served  BIGINT NOT NULL DEFAULT 0,
    detail        TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_content_moderation_archive_audits_log
    ON content_moderation_archive_access_audits(log_id, created_at DESC);

CREATE TABLE IF NOT EXISTS content_moderation_retry_operations (
    id              BIGSERIAL PRIMARY KEY,
    operation_key   VARCHAR(255) NOT NULL UNIQUE,
    operation_type  VARCHAR(32) NOT NULL,
    log_id          BIGINT REFERENCES content_moderation_logs(id),
    payload         JSONB NOT NULL DEFAULT '{}'::jsonb,
    attempts        INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    leased_until    TIMESTAMPTZ,
    last_error      TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_content_moderation_retry_due
    ON content_moderation_retry_operations(next_attempt_at, id)
    WHERE completed_at IS NULL;

CREATE TABLE IF NOT EXISTS security_policy_keywords (
    id         BIGSERIAL PRIMARY KEY,
    group_id   BIGINT REFERENCES groups(id) ON DELETE CASCADE,
    keyword    VARCHAR(200) NOT NULL,
    category   VARCHAR(50) NOT NULL DEFAULT '',
    enabled    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_secpol_kw_global_unique
    ON security_policy_keywords(keyword)
    WHERE group_id IS NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_secpol_kw_group_unique
    ON security_policy_keywords(group_id, keyword)
    WHERE group_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_secpol_kw_group_id
    ON security_policy_keywords(group_id);
CREATE INDEX IF NOT EXISTS idx_secpol_kw_enabled
    ON security_policy_keywords(enabled);
CREATE INDEX IF NOT EXISTS idx_secpol_kw_deleted_at
    ON security_policy_keywords(deleted_at);

CREATE TABLE IF NOT EXISTS usage_policy_violations (
    id                   BIGSERIAL PRIMARY KEY,
    user_id              BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    request_id           VARCHAR(64) NOT NULL DEFAULT '',
    client_request_id    VARCHAR(64) NOT NULL DEFAULT '',
    api_key_id           BIGINT,
    account_id           BIGINT,
    group_id             BIGINT,
    platform             VARCHAR(32) NOT NULL DEFAULT '',
    model                VARCHAR(100) NOT NULL DEFAULT '',
    inbound_endpoint     VARCHAR(256) NOT NULL DEFAULT '',
    status_code          INTEGER,
    upstream_status_code INTEGER,
    error_message        TEXT NOT NULL DEFAULT '',
    auto_banned          BOOLEAN NOT NULL DEFAULT FALSE,
    skip_reason          VARCHAR(32) NOT NULL DEFAULT '',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_usage_policy_violations_request_id
    ON usage_policy_violations (request_id)
    WHERE request_id <> '';

CREATE INDEX IF NOT EXISTS idx_usage_policy_violations_user_created
    ON usage_policy_violations (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_usage_policy_violations_created
    ON usage_policy_violations (created_at DESC);
