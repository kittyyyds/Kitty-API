//go:build unit

package migrations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKeyRiskPatrolMigration(t *testing.T) {
	data, err := FS.ReadFile("958_key_risk_patrol.sql")
	require.NoError(t, err)
	sql := string(data)
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS key_risk_control")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS key_risk_events")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS key_risk_outbox_items")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS key_risk_recipients")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS key_risk_deliveries")
}
