-- Retire the built-in Risk Control Center (content moderation, cyber_policy
-- auto-ban, group security policy, usage policy) while keeping only the
-- standalone risk_distill engine (and preserving settings.risk_distill_config).

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'users'
          AND column_name = 'usage_policy_unban_at'
    ) THEN
        UPDATE users
        SET status = 'active',
            usage_policy_unban_at = NULL,
            updated_at = CURRENT_TIMESTAMP
        WHERE deleted_at IS NULL
          AND status = 'disabled'
          AND usage_policy_unban_at IS NOT NULL;
    END IF;
END $$;

DROP INDEX IF EXISTS idx_users_usage_policy_unban_at;

ALTER TABLE users
    DROP COLUMN IF EXISTS usage_policy_unban_at,
    ADD COLUMN IF NOT EXISTS risk_distill_unban_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_users_risk_distill_unban_at
    ON users (risk_distill_unban_at)
    WHERE deleted_at IS NULL
      AND risk_distill_unban_at IS NOT NULL;

CREATE TABLE IF NOT EXISTS risk_distill_logs (
    id              BIGSERIAL PRIMARY KEY,
    request_id      VARCHAR(128) NOT NULL DEFAULT '',
    user_id         BIGINT REFERENCES users(id) ON DELETE SET NULL,
    user_email      VARCHAR(320) NOT NULL DEFAULT '',
    api_key_id      BIGINT REFERENCES api_keys(id) ON DELETE SET NULL,
    api_key_name    VARCHAR(255) NOT NULL DEFAULT '',
    group_id        BIGINT REFERENCES groups(id) ON DELETE SET NULL,
    group_name      VARCHAR(255) NOT NULL DEFAULT '',
    endpoint        VARCHAR(128) NOT NULL DEFAULT '',
    provider        VARCHAR(64) NOT NULL DEFAULT '',
    protocol        VARCHAR(64) NOT NULL DEFAULT '',
    model           VARCHAR(255) NOT NULL DEFAULT '',
    mode            VARCHAR(32) NOT NULL DEFAULT '',
    action          VARCHAR(32) NOT NULL DEFAULT '',
    layer           VARCHAR(64) NOT NULL DEFAULT '',
    category        VARCHAR(64) NOT NULL DEFAULT '',
    detail          VARCHAR(255) NOT NULL DEFAULT '',
    strike          BOOLEAN NOT NULL DEFAULT FALSE,
    strike_count    INT NOT NULL DEFAULT 0,
    auto_disposed   BOOLEAN NOT NULL DEFAULT FALSE,
    coding_agent    BOOLEAN NOT NULL DEFAULT FALSE,
    base64_expanded BOOLEAN NOT NULL DEFAULT FALSE,
    request_stage   VARCHAR(64) NOT NULL DEFAULT 'http',
    input_excerpt   TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_risk_distill_logs_created_at
    ON risk_distill_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_risk_distill_logs_user_created
    ON risk_distill_logs (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_risk_distill_logs_action_created
    ON risk_distill_logs (action, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_risk_distill_logs_layer_created
    ON risk_distill_logs (layer, created_at DESC);

DO $$
BEGIN
    IF to_regclass('public.content_moderation_logs') IS NOT NULL THEN
        INSERT INTO risk_distill_logs (
            request_id, user_id, user_email, api_key_id, api_key_name,
            group_id, group_name, endpoint, provider, protocol, model,
            mode, action, layer, category, detail, strike, strike_count,
            auto_disposed, coding_agent, base64_expanded, request_stage,
            input_excerpt, created_at
        )
        SELECT
            COALESCE(request_id, ''),
            user_id,
            COALESCE(user_email, ''),
            api_key_id,
            COALESCE(api_key_name, ''),
            group_id,
            COALESCE(group_name, ''),
            COALESCE(endpoint, ''),
            COALESCE(provider, ''),
            COALESCE(protocol, ''),
            COALESCE(model, ''),
            COALESCE(mode, ''),
            COALESCE(action, ''),
            COALESCE(decision_source, ''),
            COALESCE(highest_category, ''),
            COALESCE(matched_keyword, ''),
            COALESCE(violation_count, 0) > 0,
            COALESCE(violation_count, 0),
            COALESCE(auto_banned, FALSE),
            COALESCE(input_excerpt, '') LIKE '%coding_agent=true%',
            COALESCE(input_excerpt, '') LIKE '%b64=true%',
            COALESCE(NULLIF(request_stage, ''), 'http'),
            COALESCE(input_excerpt, ''),
            created_at
        FROM content_moderation_logs
        WHERE action IN ('distill_block', 'hard_policy_block', 'risk_distill_observe');
    END IF;
END $$;

INSERT INTO settings (key, value, updated_at)
VALUES ('risk_distill_config', '{"enabled":false,"mode":"enforce","distill_enabled":true,"hard_policy_enabled":true,"include_system":true,"record_logs":true}', NOW())
ON CONFLICT (key) DO NOTHING;

DELETE FROM settings
WHERE key LIKE 'content_moderation_%'
   OR key LIKE 'prompt_audit_%'
   OR key LIKE 'security_penalty_%'
   OR key LIKE 'risk_control_%'
   OR key LIKE 'cyber_session_%'
   OR key IN ('cyber_policy_user_allowlist', 'usage_policy_config');

UPDATE groups
SET security_policy_enabled = FALSE,
    security_policy_email_enabled = FALSE
WHERE security_policy_enabled OR security_policy_email_enabled;

DROP TABLE IF EXISTS
    content_moderation_archive_access_audits,
    content_moderation_log_chunks,
    content_moderation_retry_operations,
    content_moderation_logs,
    prompt_audit_events,
    prompt_audit_jobs,
    security_policy_keywords,
    unified_risk_migration_audits,
    unified_risk_migration_stage,
    unified_risk_migration_state,
    usage_policy_violations;
