//go:build unit

package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRetireBuiltinRiskCenterMigrationKeepsOnlyRiskDistill(t *testing.T) {
	body, err := FS.ReadFile("957_retire_builtin_risk_center_keep_distill.sql")
	require.NoError(t, err)
	sql := string(body)

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS risk_distill_logs")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS risk_distill_unban_at TIMESTAMPTZ")
	require.Contains(t, sql, "DROP COLUMN IF EXISTS usage_policy_unban_at")
	require.Contains(t, sql, "key LIKE 'content_moderation_%'")
	require.Contains(t, sql, "key LIKE 'risk_control_%'")
	require.Contains(t, sql, "key LIKE 'cyber_session_%'")
	require.Contains(t, sql, "'cyber_policy_user_allowlist', 'usage_policy_config'")
	require.Contains(t, sql, "VALUES ('risk_distill_config'")
	require.Contains(t, sql, "content_moderation_logs")
	require.Contains(t, sql, "usage_policy_violations")
	require.Contains(t, sql, "security_policy_keywords")
	require.NotContains(t, sql, "DELETE FROM settings\nWHERE key LIKE 'risk_distill")
}
