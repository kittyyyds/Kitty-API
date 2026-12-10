package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKittyWeishawRiskControlCenterMigration960(t *testing.T) {
	raw, err := FS.ReadFile("960_kitty_weishaw_risk_control_center.sql")
	require.NoError(t, err)
	sql := string(raw)

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS content_moderation_logs")
	require.Contains(t, sql, "matched_keyword")
	require.Contains(t, sql, "engine_meta")
	require.Contains(t, sql, "input_excerpt")
	require.Contains(t, sql, "idx_content_moderation_logs_created_at")
	require.Contains(t, sql, "idx_content_moderation_logs_user_created_at")
	require.Contains(t, sql, "idx_content_moderation_logs_flagged_created_at")
	require.Contains(t, sql, "INSERT INTO settings")
	require.Contains(t, sql, "'risk_control_enabled'")
	require.Contains(t, sql, "ON CONFLICT (key) DO NOTHING")
	require.False(t, strings.Contains(strings.ToUpper(sql), "DROP TABLE"), "migration 960 must never drop existing risk_distill or other tables")
}
