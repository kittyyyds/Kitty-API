package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestClearUserUnbanTimestamp_ClearsRiskDistillUnbanAtAndNeverReferencesDroppedColumn(t *testing.T) {
	// Static guardrail: migration 957 dropped users.usage_policy_unban_at and
	// replaced it with users.risk_distill_unban_at.
	src, err := os.ReadFile("user_repo.go")
	require.NoError(t, err)
	require.NotContains(t, string(src), "usage_policy_unban_at")
	require.Contains(t, string(src), "risk_distill_unban_at")
	require.Contains(t, string(src), "clearUserUnbanTimestamp(")

	// Runtime verification against real ent + sqlite users table with
	// risk_distill_unban_at column added (matching migration 957).
	repo, _ := newUserEntRepo(t)
	ctx := context.Background()

	_, err = repo.sql.ExecContext(ctx, `ALTER TABLE users ADD COLUMN risk_distill_unban_at DATETIME`)
	require.NoError(t, err)

	user := &service.User{
		Email:        "unban-test@example.com",
		Username:     "unban-test",
		PasswordHash: "hash",
		Role:         service.RoleUser,
		Status:       service.StatusDisabled,
	}
	require.NoError(t, repo.Create(ctx, user))

	until := time.Now().UTC().Add(time.Hour)
	_, err = repo.sql.ExecContext(ctx, `UPDATE users SET risk_distill_unban_at = $1 WHERE id = $2`, until, user.ID)
	require.NoError(t, err)

	require.NoError(t, clearUserUnbanTimestamp(ctx, repo.sql, user.ID))

	rows, err := repo.sql.QueryContext(ctx, `SELECT risk_distill_unban_at IS NOT NULL FROM users WHERE id = $1`, user.ID)
	require.NoError(t, err)
	require.True(t, rows.Next())
	var hasUnbanAt bool
	require.NoError(t, rows.Scan(&hasUnbanAt))
	require.NoError(t, rows.Close())
	require.False(t, hasUnbanAt, "activating user must clear risk_distill_unban_at")

	// Idempotent when risk_distill_unban_at is already NULL.
	require.NoError(t, clearUserUnbanTimestamp(ctx, repo.sql, user.ID))
}
