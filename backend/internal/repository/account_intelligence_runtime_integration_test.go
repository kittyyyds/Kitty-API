//go:build integration

package repository

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Uses independent, committed transactions and multiple repository instances:
// running these tests in AccountRepoSuite's enclosing transaction would hide
// the cross-connection locks that this regression suite is intended to prove.
func TestIQRepositoryIntegration(t *testing.T) {
	client := testEntClient(t)
	ctx := context.Background()
	newRepo := func() *accountRepository { return newAccountRepositoryWithSQL(client, integrationDB, nil) }
	create := func(t *testing.T, typ string, schedulable bool) (*accountRepository, *service.Account) {
		t.Helper()
		r := newRepo()
		a := &service.Account{Name: "iq-" + uuid.NewString(), Platform: service.PlatformOpenAI, Type: typ,
			Status: service.StatusActive, Schedulable: schedulable, Concurrency: 1,
			Credentials: map[string]any{}, Extra: map[string]any{}}
		require.NoError(t, r.Create(ctx, a))
		t.Cleanup(func() {
			_, _ = integrationDB.ExecContext(ctx, `DELETE FROM settings WHERE key=$1`, intelligenceScheduleKey(a.ID))
			_, _ = integrationDB.ExecContext(ctx, `DELETE FROM accounts WHERE id=$1`, a.ID)
		})
		return r, a
	}
	plan := func(t *testing.T, r *accountRepository, id int64) *service.AccountIntelligenceSchedule {
		t.Helper()
		p, err := r.IntelligenceScheduleGet(ctx, id)
		require.NoError(t, err)
		require.NotNil(t, p)
		return p
	}
	start := func(t *testing.T, r *accountRepository, id int64, status string) *service.AccountIntelligenceTest {
		t.Helper()
		p := plan(t, r, id)
		claimed, err := r.IntelligenceScheduleClaimNow(ctx, p, time.Now())
		require.NoError(t, err)
		require.True(t, claimed, "a stopped account must still admit a probe")
		item := &service.AccountIntelligenceTest{ID: uuid.NewString(), RequestID: p.LeaseID, AccountID: id,
			Source: "scheduled", Kind: p.Kind, Model: p.Model, ReasoningEffort: p.ReasoningEffort,
			ScheduleRevision: p.Revision, ScheduleLeaseID: p.LeaseID, Status: "running", CreatedAt: time.Now()}
		_, inserted, err := r.IntelligenceClaim(ctx, item)
		require.NoError(t, err)
		require.True(t, inserted)
		now := time.Now()
		item.Status, item.FinishedAt = status, &now
		return item
	}
	finish := func(t *testing.T, r *accountRepository, id int64, status string) {
		t.Helper()
		item := start(t, r, id, status)
		if status == "error" {
			item.Error = "balance_or_quota"
		}
		require.NoError(t, r.IntelligenceFinishScheduled(ctx, item))
	}
	assertDefault := func(t *testing.T, p *service.AccountIntelligenceSchedule) {
		t.Helper()
		require.True(t, p.Enabled)
		require.Equal(t, "candy", p.Kind)
		require.Equal(t, "gpt-6.1-sol", p.Model)
		require.Equal(t, "low", p.ReasoningEffort)
		require.Equal(t, "* * * * *", p.CronExpression)
		require.Equal(t, 20, p.MaxResults)
		require.True(t, p.AutoPauseEnabled)
		require.Equal(t, 4, p.PauseThreshold)
		require.Equal(t, 4, p.ResumeThreshold)
		require.NotNil(t, p.NextRunAt)
	}

	t.Run("central_create_apikey_oauth_setup_token", func(t *testing.T) {
		for _, typ := range []string{service.AccountTypeAPIKey, service.AccountTypeOAuth, service.AccountTypeSetupToken} {
			t.Run(typ, func(t *testing.T) { r, a := create(t, typ, true); assertDefault(t, plan(t, r, a.ID)) })
		}
	})
	t.Run("central_create_free_oauth_setup_token", func(t *testing.T) {
		for _, typ := range []string{service.AccountTypeOAuth, service.AccountTypeSetupToken} {
			for _, grouped := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/grouped=%t", typ, grouped), func(t *testing.T) {
					r := newRepo()
					a := &service.Account{Name: "iq-free-" + uuid.NewString(), Platform: service.PlatformOpenAI,
						Type: typ, Status: service.StatusActive, Schedulable: true, Concurrency: 1,
						Credentials: map[string]any{"plan_type": "free"}}
					var err error
					if grouped {
						err = r.CreateWithAccountGroups(ctx, a, nil)
					} else {
						err = r.Create(ctx, a)
					}
					require.NoError(t, err)
					t.Cleanup(func() {
						_, _ = integrationDB.ExecContext(ctx, `DELETE FROM settings WHERE key=$1`, intelligenceScheduleKey(a.ID))
						_, _ = integrationDB.ExecContext(ctx, `DELETE FROM accounts WHERE id=$1`, a.ID)
					})
					require.Equal(t, service.AccountStatusInactive, a.Status)
					require.False(t, a.Schedulable)
					var status string
					var schedulable bool
					require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT status,schedulable FROM accounts WHERE id=$1`, a.ID).Scan(&status, &schedulable))
					require.Equal(t, service.AccountStatusInactive, status)
					require.False(t, schedulable)
					p := plan(t, r, a.ID)
					assertDefault(t, p)
					require.False(t, p.AutoPausedByIntelligence)
				})
			}
		}
	})
	t.Run("central_create_duplicate_and_legacy_service", func(t *testing.T) {
		r := newRepo()
		duplicate := &service.Account{Name: "iq-duplicate-" + uuid.NewString(), Platform: service.PlatformOpenAI,
			Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: false, Concurrency: 1}
		require.NoError(t, r.CreateWithAccountGroups(ctx, duplicate, nil))
		t.Cleanup(func() {
			_, _ = integrationDB.ExecContext(ctx, `DELETE FROM settings WHERE key=$1`, intelligenceScheduleKey(duplicate.ID))
			_, _ = integrationDB.ExecContext(ctx, `DELETE FROM accounts WHERE id=$1`, duplicate.ID)
		})
		assertDefault(t, plan(t, r, duplicate.ID))
		stored, err := r.GetByID(ctx, duplicate.ID)
		require.NoError(t, err)
		require.False(t, stored.Schedulable)
		legacy := service.NewAccountService(r, nil)
		a, err := legacy.Create(ctx, service.CreateAccountRequest{Name: "iq-service-" + uuid.NewString(), Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth})
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = integrationDB.ExecContext(ctx, `DELETE FROM settings WHERE key=$1`, intelligenceScheduleKey(a.ID))
			_, _ = integrationDB.ExecContext(ctx, `DELETE FROM accounts WHERE id=$1`, a.ID)
		})
		assertDefault(t, plan(t, r, a.ID))
	})
	t.Run("central_create_caller_transaction_rollback", func(t *testing.T) {
		r := newRepo()
		tx, err := client.Tx(ctx)
		require.NoError(t, err)
		t.Cleanup(func() { _ = tx.Rollback() })
		txctx := dbent.NewTxContext(ctx, tx)
		a := &service.Account{Name: "iq-tx-" + uuid.NewString(), Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth, Status: service.StatusActive, Concurrency: 1}
		require.NoError(t, r.Create(txctx, a))
		inside := newAccountRepositoryWithSQL(tx.Client(), tx.Client(), nil)
		assertDefault(t, plan(t, inside, a.ID))
		require.NoError(t, tx.Rollback())
		_, err = r.GetByID(ctx, a.ID)
		require.ErrorIs(t, err, service.ErrAccountNotFound)
		p, err := r.IntelligenceScheduleGet(ctx, a.ID)
		require.NoError(t, err)
		require.Nil(t, p)
	})
	t.Run("four_wrong_pause_probe_while_paused_four_right_resume", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		for n := 0; n < 3; n++ {
			finish(t, r, a.ID, "incorrect")
		}
		finish(t, r, a.ID, "error")
		require.Equal(t, 3, plan(t, r, a.ID).ConsecutiveIncorrect)
		finish(t, r, a.ID, "incorrect")
		p := plan(t, r, a.ID)
		require.True(t, p.AutoPausedByIntelligence)
		stored, err := r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		require.False(t, stored.Schedulable)
		for n := 0; n < 3; n++ {
			finish(t, r, a.ID, "correct")
		}
		stored, err = r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		require.False(t, stored.Schedulable)
		finish(t, r, a.ID, "correct")
		stored, err = r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		require.True(t, stored.Schedulable)
		require.False(t, plan(t, r, a.ID).AutoPausedByIntelligence)
	})
	t.Run("duplicate_completion_counts_once_across_connections", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		item := start(t, r, a.ID, "incorrect")
		var wg sync.WaitGroup
		errors := make(chan error, 12)
		for n := 0; n < 12; n++ {
			wg.Add(1)
			go func() { defer wg.Done(); errors <- newRepo().IntelligenceFinishScheduled(ctx, item) }()
		}
		wg.Wait()
		close(errors)
		for err := range errors {
			require.NoError(t, err)
		}
		require.Equal(t, 1, plan(t, r, a.ID).ConsecutiveIncorrect)
	})
	t.Run("concurrent_unique_results_do_not_lose_counters", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		p := plan(t, r, a.ID)
		p.PauseThreshold = 20
		ok, err := r.IntelligenceScheduleSave(ctx, p, p.Revision)
		require.NoError(t, err)
		require.True(t, ok)
		var wg sync.WaitGroup
		errors := make(chan error, 8)
		for n := 0; n < 8; n++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r := newRepo()
				deadline := time.Now().Add(10 * time.Second)
				for time.Now().Before(deadline) {
					p, err := r.IntelligenceScheduleGet(ctx, a.ID)
					if err != nil {
						errors <- err
						return
					}
					claimed, err := r.IntelligenceScheduleClaimNow(ctx, p, time.Now())
					if err != nil {
						errors <- err
						return
					}
					if !claimed {
						time.Sleep(time.Millisecond)
						continue
					}
					item := &service.AccountIntelligenceTest{ID: uuid.NewString(), RequestID: p.LeaseID, AccountID: a.ID,
						Source: "scheduled", Kind: p.Kind, Model: p.Model, ReasoningEffort: p.ReasoningEffort, ScheduleRevision: p.Revision, ScheduleLeaseID: p.LeaseID, Status: "running", CreatedAt: time.Now()}
					_, inserted, err := r.IntelligenceClaim(ctx, item)
					if err != nil {
						errors <- err
						return
					}
					if !inserted {
						errors <- fmt.Errorf("result not inserted")
						return
					}
					now := time.Now()
					item.Status, item.FinishedAt = "incorrect", &now
					errors <- r.IntelligenceFinishScheduled(ctx, item)
					return
				}
				errors <- fmt.Errorf("execution lease starved")
			}()
		}
		wg.Wait()
		close(errors)
		for err := range errors {
			require.NoError(t, err)
		}
		require.Equal(t, 8, plan(t, r, a.ID).ConsecutiveIncorrect)
	})
	t.Run("manual_stop_already_false_fences_inflight_result", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		for n := 0; n < 4; n++ {
			finish(t, r, a.ID, "incorrect")
		}
		for n := 0; n < 3; n++ {
			finish(t, r, a.ID, "correct")
		}
		old := start(t, r, a.ID, "correct")
		require.NoError(t, newRepo().SetSchedulable(ctx, a.ID, false))
		require.NoError(t, r.IntelligenceFinishScheduled(ctx, old))
		for n := 0; n < 4; n++ {
			finish(t, r, a.ID, "correct")
		}
		stored, err := r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		require.False(t, stored.Schedulable)
		require.False(t, plan(t, r, a.ID).AutoPausedByIntelligence)
	})
	t.Run("manual_stop_races_fourth_correct_always_wins", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		for n := 0; n < 4; n++ {
			finish(t, r, a.ID, "incorrect")
		}
		for n := 0; n < 3; n++ {
			finish(t, r, a.ID, "correct")
		}
		item := start(t, r, a.ID, "correct")
		var wg sync.WaitGroup
		errors := make(chan error, 2)
		wg.Add(2)
		go func() { defer wg.Done(); errors <- newRepo().SetSchedulable(ctx, a.ID, false) }()
		go func() { defer wg.Done(); errors <- newRepo().IntelligenceFinishScheduled(ctx, item) }()
		wg.Wait()
		close(errors)
		for err := range errors {
			require.NoError(t, err)
		}
		stored, err := r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		require.False(t, stored.Schedulable)
		require.False(t, plan(t, r, a.ID).AutoPausedByIntelligence)
	})
	t.Run("manual_unowned_stop_and_balance_errors_never_enable", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, false)
		for n := 0; n < 4; n++ {
			finish(t, r, a.ID, "incorrect")
		}
		finish(t, r, a.ID, "error")
		for n := 0; n < 4; n++ {
			finish(t, r, a.ID, "correct")
		}
		stored, err := r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		require.False(t, stored.Schedulable)
		require.False(t, plan(t, r, a.ID).AutoPausedByIntelligence)
	})
	t.Run("free_oauth_and_setup_token_cannot_resume", func(t *testing.T) {
		for _, typ := range []string{service.AccountTypeOAuth, service.AccountTypeSetupToken} {
			r, a := create(t, typ, true)
			for n := 0; n < 4; n++ {
				finish(t, r, a.ID, "incorrect")
			}
			_, err := integrationDB.ExecContext(ctx, `UPDATE accounts SET credentials='{"plan_type":"FREE"}'::jsonb WHERE id=$1`, a.ID)
			require.NoError(t, err)
			for n := 0; n < 4; n++ {
				finish(t, r, a.ID, "correct")
			}
			stored, err := r.GetByID(ctx, a.ID)
			require.NoError(t, err)
			require.False(t, stored.Schedulable)
		}
	})
	t.Run("stale_metadata_update_preserves_owned_pause", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		stale, err := r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		for n := 0; n < 4; n++ {
			finish(t, r, a.ID, "incorrect")
		}
		stale.Name += "-edited"
		require.NoError(t, r.Update(ctx, stale))
		stored, err := r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		require.False(t, stored.Schedulable)
		require.True(t, plan(t, r, a.ID).AutoPausedByIntelligence)
	})
	t.Run("save_preserves_latest_locked_streak_and_old_explicit_config", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		stale := plan(t, r, a.ID)
		finish(t, r, a.ID, "incorrect")
		stale.CronExpression = "*/2 * * * *"
		ok, err := r.IntelligenceScheduleSave(ctx, stale, stale.Revision)
		require.NoError(t, err)
		require.True(t, ok)
		require.Equal(t, 1, plan(t, r, a.ID).ConsecutiveIncorrect)
		stale.Enabled, stale.AutoPauseEnabled, stale.ReasoningEffort, stale.MaxResults = false, false, "", 71
		ok, err = r.IntelligenceScheduleSave(ctx, stale, stale.Revision)
		require.NoError(t, err)
		require.True(t, ok)
		stored, err := r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		stored.Name += "-import-update"
		require.NoError(t, r.Update(ctx, stored))
		p := plan(t, r, a.ID)
		require.False(t, p.Enabled)
		require.False(t, p.AutoPauseEnabled)
		require.Empty(t, p.ReasoningEffort)
		require.Equal(t, 71, p.MaxResults)
	})
	t.Run("busy_manual_probe_does_not_consume_due_schedule", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		p := plan(t, r, a.ID)
		item := &service.AccountIntelligenceTest{ID: uuid.NewString(), RequestID: uuid.NewString(), AccountID: a.ID, Source: "manual", Status: "running", CreatedAt: time.Now()}
		_, _, err := r.IntelligenceClaim(ctx, item)
		require.NoError(t, err)
		claimed, err := r.IntelligenceScheduleClaimNow(ctx, p, time.Now())
		require.NoError(t, err)
		require.False(t, claimed)
		require.True(t, plan(t, r, a.ID).NextRunAt.Equal(*p.NextRunAt))
	})
	t.Run("failed_atomic_write_rolls_back_result_and_routing", func(t *testing.T) {
		r, a := create(t, service.AccountTypeAPIKey, true)
		for n := 0; n < 3; n++ {
			finish(t, r, a.ID, "incorrect")
		}
		item := start(t, r, a.ID, "incorrect")
		// Fail the final settings write after the result, account and outbox
		// mutations, so PostgreSQL must roll back the whole transition.
		constraint := "iq_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
		_, err := integrationDB.ExecContext(ctx, fmt.Sprintf(`ALTER TABLE settings ADD CONSTRAINT %s CHECK (key <> '%s' OR COALESCE((value::jsonb->>'auto_paused_by_intelligence')::boolean,false)=false)`, constraint, intelligenceScheduleKey(a.ID)))
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = integrationDB.ExecContext(ctx, `ALTER TABLE settings DROP CONSTRAINT IF EXISTS `+constraint)
		})
		require.Error(t, r.IntelligenceFinishScheduled(ctx, item))
		stored, err := r.GetByID(ctx, a.ID)
		require.NoError(t, err)
		require.True(t, stored.Schedulable)
		require.Equal(t, 3, plan(t, r, a.ID).ConsecutiveIncorrect)
		var status string
		require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT status FROM account_intelligence_tests WHERE id=$1`, item.ID).Scan(&status))
		require.Equal(t, "running", status)
		_, err = integrationDB.ExecContext(ctx, `ALTER TABLE settings DROP CONSTRAINT `+constraint)
		require.NoError(t, err)
		require.NoError(t, r.IntelligenceFinishScheduled(ctx, item))
		require.True(t, plan(t, r, a.ID).AutoPausedByIntelligence)
	})
}
