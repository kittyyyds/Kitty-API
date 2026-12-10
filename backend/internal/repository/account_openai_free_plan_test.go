package repository

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAccountRepository_FreePlanCASMatchesOAuthAndSetupToken(t *testing.T) {
	for _, accountType := range []string{service.AccountTypeOAuth, service.AccountTypeSetupToken} {
		t.Run(accountType, func(t *testing.T) {
			exec := &recordingSQLExecutor{result: rowsAffectedResult(1)}
			repo := newAccountRepositoryWithSQL(nil, exec, nil)
			proxy := int64(23)
			attempt := &service.Account{ID: 42, Platform: service.PlatformOpenAI, Type: accountType, ProxyID: &proxy,
				Credentials: map[string]any{"access_token": "observed", "plan_type": "plus"}}
			applied, err := repo.ApplyOpenAIFreePlanIfUnchanged(context.Background(), attempt)
			require.NoError(t, err)
			require.True(t, applied)
			require.Len(t, exec.execQueries, 1)
			query := normalizeSQLWhitespace(exec.execQueries[0])
			for _, part := range []string{"WITH updated AS", "a.deleted_at IS NULL", "a.platform = $3", "a.type = $4", "a.credentials = $5::jsonb", "a.proxy_id IS NOT DISTINCT FROM $6", "status = $1, schedulable = FALSE", "INSERT INTO scheduler_outbox"} {
				require.Contains(t, query, part)
			}
			require.NotContains(t, query, "extra =")
			require.Len(t, exec.execArgs[0], 7)
			require.Equal(t, service.AccountStatusInactive, exec.execArgs[0][0])
			require.Equal(t, accountType, exec.execArgs[0][3])
			raw, err := json.Marshal(attempt.Credentials)
			require.NoError(t, err)
			require.JSONEq(t, string(raw), exec.execArgs[0][4].(string))
			require.Equal(t, &proxy, exec.execArgs[0][5])
			require.Equal(t, service.SchedulerOutboxEventAccountChanged, exec.execArgs[0][6])
			require.Equal(t, "plus", attempt.GetCredential("plan_type"), "the observed snapshot must stay unchanged")
		})
	}
}

func TestAccountRepository_FreePlanCASRejectsIneligibleAccounts(t *testing.T) {
	for _, attempt := range []*service.Account{nil,
		{Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey},
		{Platform: service.PlatformGrok, Type: service.AccountTypeOAuth},
	} {
		exec := &recordingSQLExecutor{result: rowsAffectedResult(1)}
		applied, err := newAccountRepositoryWithSQL(nil, exec, nil).ApplyOpenAIFreePlanIfUnchanged(context.Background(), attempt)
		require.NoError(t, err)
		require.False(t, applied)
		require.Empty(t, exec.execQueries)
	}
}

func TestAccountRepository_FreePlanCASMissAndAtomicWriteError(t *testing.T) {
	attempt := &service.Account{ID: 42, Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth}
	for _, mode := range []string{"stale snapshot", "write error"} {
		t.Run(mode, func(t *testing.T) {
			exec := &recordingSQLExecutor{result: rowsAffectedResult(0)}
			if mode == "write error" {
				exec.err = errors.New("synthetic outbox failure")
			}
			applied, err := newAccountRepositoryWithSQL(nil, exec, nil).ApplyOpenAIFreePlanIfUnchanged(context.Background(), attempt)
			require.False(t, applied)
			if exec.err != nil {
				require.ErrorIs(t, err, exec.err)
			} else {
				require.NoError(t, err)
			}
			require.Len(t, exec.execQueries, 1)
		})
	}
	var missing *accountRepository
	applied, err := missing.ApplyOpenAIFreePlanIfUnchanged(context.Background(), attempt)
	require.Error(t, err)
	require.False(t, applied)
}

func TestAccountRepository_FreePlanCASUsesEnclosingTransaction(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	mock.ExpectBegin()
	tx, err := client.Tx(context.Background())
	require.NoError(t, err)
	outside := &recordingSQLExecutor{err: errors.New("non-transactional write forbidden")}
	repo := newAccountRepositoryWithSQL(client, outside, nil)
	mock.ExpectExec("WITH updated AS").WithArgs(service.AccountStatusInactive, int64(42), service.PlatformOpenAI,
		service.AccountTypeSetupToken, `{"access_token":"observed"}`, nil, service.SchedulerOutboxEventAccountChanged).
		WillReturnResult(sqlmock.NewResult(0, 1))
	applied, err := repo.ApplyOpenAIFreePlanIfUnchanged(dbent.NewTxContext(context.Background(), tx),
		&service.Account{ID: 42, Platform: service.PlatformOpenAI, Type: service.AccountTypeSetupToken,
			Credentials: map[string]any{"access_token": "observed"}})
	require.NoError(t, err)
	require.True(t, applied)
	require.Empty(t, outside.execQueries)
	mock.ExpectRollback()
	require.NoError(t, tx.Rollback())
	require.NoError(t, mock.ExpectationsWereMet())
}
