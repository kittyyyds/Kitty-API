-- Add eligible cache token numerator/denominator columns to pre-aggregated dashboard tables.
-- Columns stay nullable so pre-migration buckets (NULL) are cleanly distinguished from
-- post-migration buckets with legitimately zero eligible prompt tokens (0).

ALTER TABLE usage_dashboard_hourly
    ADD COLUMN IF NOT EXISTS cache_eligible_read_tokens BIGINT,
    ADD COLUMN IF NOT EXISTS cache_eligible_prompt_tokens BIGINT;

ALTER TABLE usage_dashboard_daily
    ADD COLUMN IF NOT EXISTS cache_eligible_read_tokens BIGINT,
    ADD COLUMN IF NOT EXISTS cache_eligible_prompt_tokens BIGINT;
