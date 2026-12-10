//go:build unit

package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRestoreContentModerationMigrationKeepsSwitchesOff(t *testing.T) {
	body, err := FS.ReadFile("956_restore_content_moderation_and_security_policy.sql")
	require.NoError(t, err)
	sql := string(body)

	require.Contains(t, sql, "VALUES ('risk_control_enabled', 'false', NOW())")
	require.Contains(t, sql, `'{"enabled":false,"auto_ban_enabled":true,"ban_threshold":1}'`)
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS usage_policy_unban_at TIMESTAMPTZ")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS security_policy_enabled BOOLEAN NOT NULL DEFAULT FALSE")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS content_moderation_logs")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS content_moderation_log_chunks")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS content_moderation_archive_access_audits")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS content_moderation_retry_operations")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS security_policy_keywords")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS usage_policy_violations")
}
