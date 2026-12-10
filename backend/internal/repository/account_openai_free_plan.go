package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

var _ service.OpenAIFreePlanRepository = (*accountRepository)(nil)

// Observe the exact credential/proxy that returned Free, including Setup Token
// accounts, without importing unrelated inference-401 persistence changes.
func (r *accountRepository) ApplyOpenAIFreePlanIfUnchanged(ctx context.Context, attempted *service.Account) (bool, error) {
	if !attempted.IsOpenAIOAuthLike() {
		return false, nil
	}
	if r == nil || r.sql == nil {
		return false, errors.New("account repository SQL executor is not configured")
	}
	if scoped := r.accountTransactionScope(ctx); scoped != r {
		applied, err := scoped.ApplyOpenAIFreePlanIfUnchanged(ctx, attempted)
		if applied && err == nil {
			service.AfterAccountCommit(ctx, func(committed context.Context) { r.syncSchedulerAccountSnapshotDetached(committed, attempted.ID) })
		}
		return applied, err
	}
	expectedJSON, err := json.Marshal(normalizeJSONMap(attempted.Credentials))
	if err != nil {
		return false, err
	}
	const query = `
		WITH updated AS (
		UPDATE accounts AS a
		SET credentials = a.credentials || '{"plan_type":"free","subscription_expires_at":"","subscription_is_delinquent":null}'::jsonb,
			status = $1, schedulable = FALSE, updated_at = NOW()` + openAIRefreshAccountMatch + `
			AND (a.status <> $1 OR a.schedulable OR a.credentials ->> 'plan_type' IS DISTINCT FROM 'free')` + openAIRefreshAccountChangedOutbox
	result, err := r.sql.ExecContext(ctx, query, service.AccountStatusInactive, attempted.ID, service.PlatformOpenAI,
		attempted.Type, string(expectedJSON), attempted.ProxyID, service.SchedulerOutboxEventAccountChanged)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		return false, err
	}
	r.syncSchedulerAccountSnapshotDetached(ctx, attempted.ID)
	return true, nil
}
