package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
)

// All IQ transactions lock accounts first, then settings. No process-local
// mutex can protect a result from another app process or an administrator.
func (r *accountRepository) intelligenceTx(ctx context.Context) (*dbent.Client, func() error, func(), error) {
	if tx := dbent.TxFromContext(ctx); tx != nil {
		return tx.Client(), func() error { return nil }, func() {}, nil
	}
	tx, err := r.client.Tx(ctx)
	if errors.Is(err, dbent.ErrTxStarted) {
		return r.client, func() error { return nil }, func() {}, nil
	}
	if err != nil {
		return nil, nil, nil, err
	}
	return tx.Client(), tx.Commit, func() { _ = tx.Rollback() }, nil
}

func lockIntelligenceAccount(ctx context.Context, q sqlExecutor, id int64) (*service.Account, error) {
	rows, err := q.QueryContext(ctx, `SELECT platform,type,status,schedulable,auto_pause_on_expired,expires_at,credentials
		FROM accounts WHERE id=$1 AND deleted_at IS NULL FOR NO KEY UPDATE`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, service.ErrAccountNotFound
	}
	a := &service.Account{ID: id}
	var expires sql.NullTime
	var credentials []byte
	if err := rows.Scan(&a.Platform, &a.Type, &a.Status, &a.Schedulable, &a.AutoPauseOnExpired, &expires, &credentials); err != nil {
		return nil, err
	}
	if expires.Valid {
		a.ExpiresAt = &expires.Time
	}
	if len(credentials) > 0 {
		if err := json.Unmarshal(credentials, &a.Credentials); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func lockIntelligencePlan(ctx context.Context, q sqlExecutor, id int64) (*service.AccountIntelligenceSchedule, error) {
	rows, err := q.QueryContext(ctx, `SELECT value FROM settings WHERE key=$1 FOR UPDATE`, intelligenceScheduleKey(id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var raw string
	if err := rows.Scan(&raw); err != nil {
		return nil, err
	}
	var plan service.AccountIntelligenceSchedule
	if err := json.Unmarshal([]byte(raw), &plan); err != nil {
		return nil, err
	}
	plan.AccountID = id
	return &plan, nil
}

func writeIntelligencePlan(ctx context.Context, q sqlExecutor, plan *service.AccountIntelligenceSchedule) error {
	raw, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `UPDATE settings SET value=$2,updated_at=NOW() WHERE key=$1`, intelligenceScheduleKey(plan.AccountID), string(raw))
	return err
}

func clearIntelligencePlan(ctx context.Context, q sqlExecutor, id int64) error {
	plan, err := lockIntelligencePlan(ctx, q, id)
	if err != nil || plan == nil {
		return err
	}
	// Fence every in-flight result, including a stop issued while already stopped.
	plan.Revision++
	plan.AutoPausedByIntelligence, plan.AutoPausedAt = false, nil
	plan.ConsecutiveCorrect, plan.ConsecutiveIncorrect = 0, 0
	plan.LeaseID, plan.LeaseUntil = "", nil
	return writeIntelligencePlan(ctx, q, plan)
}

func (r *accountRepository) IntelligenceClearAutoPause(ctx context.Context, id int64) error {
	client, commit, rollback, err := r.intelligenceTx(ctx)
	if err != nil {
		return err
	}
	defer rollback()
	if _, err := lockIntelligenceAccount(ctx, client, id); err != nil {
		return err
	}
	if err := clearIntelligencePlan(ctx, client, id); err != nil {
		return err
	}
	return commit()
}

func (r *accountRepository) saveIntelligencePlan(ctx context.Context, plan *service.AccountIntelligenceSchedule, revision int64) (bool, error) {
	client, commit, rollback, err := r.intelligenceTx(ctx)
	if err != nil {
		return false, err
	}
	defer rollback()
	account, err := lockIntelligenceAccount(ctx, client, plan.AccountID)
	if err != nil {
		return false, err
	}
	current, err := lockIntelligencePlan(ctx, client, plan.AccountID)
	if err != nil {
		return false, err
	}
	if (current == nil && revision != 0) || (current != nil && current.Revision != revision) {
		return false, nil
	}
	service.PreserveIntelligenceRuntime(plan, current, account)
	plan.Revision = revision + 1
	raw, err := json.Marshal(plan)
	if err != nil {
		return false, err
	}
	if current == nil {
		_, err = client.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES($1,$2,NOW())`, intelligenceScheduleKey(plan.AccountID), string(raw))
	} else {
		err = writeIntelligencePlan(ctx, client, plan)
	}
	if err != nil {
		return false, err
	}
	if err := commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (r *accountRepository) claimIntelligencePlan(ctx context.Context, requested *service.AccountIntelligenceSchedule, now, next time.Time, immediate bool) (bool, error) {
	client, commit, rollback, err := r.intelligenceTx(ctx)
	if err != nil {
		return false, err
	}
	defer rollback()
	if _, err := lockIntelligenceAccount(ctx, client, requested.AccountID); err != nil {
		return false, err
	}
	plan, err := lockIntelligencePlan(ctx, client, requested.AccountID)
	if err != nil {
		return false, err
	}
	if plan == nil || !plan.Enabled || plan.Revision != requested.Revision || plan.NextRunAt == nil ||
		(!immediate && (plan.NextRunAt.After(now) || requested.NextRunAt == nil || !plan.NextRunAt.Equal(*requested.NextRunAt))) ||
		(plan.LeaseUntil != nil && plan.LeaseUntil.After(now)) {
		return false, nil
	}
	rows, err := client.QueryContext(ctx, `SELECT EXISTS(SELECT 1 FROM account_intelligence_tests WHERE account_id=$1 AND status='running' AND created_at>$2)`, plan.AccountID, now.Add(-6*time.Minute))
	if err != nil {
		return false, err
	}
	var running bool
	if !rows.Next() {
		err = rows.Err()
		rows.Close()
		return false, err
	}
	err = rows.Scan(&running)
	rows.Close()
	if err != nil || running {
		return false, err
	}
	originalDue := *plan.NextRunAt
	if !immediate {
		plan.NextRunAt = &next
	}
	until := now.Add(6 * time.Minute) // Longer than the five-minute request + persistence deadline.
	plan.LeaseID, plan.LeaseUntil = uuid.NewString(), &until
	plan.LastAttemptAt, plan.LastError = &now, ""
	if err := writeIntelligencePlan(ctx, client, plan); err != nil {
		return false, err
	}
	if err := commit(); err != nil {
		return false, err
	}
	requested.LeaseID, requested.LeaseUntil = plan.LeaseID, plan.LeaseUntil
	requested.NextRunAt = &originalDue
	return true, nil
}

func (r *accountRepository) IntelligenceScheduleClaimNow(ctx context.Context, plan *service.AccountIntelligenceSchedule, now time.Time) (bool, error) {
	return r.claimIntelligencePlan(ctx, plan, now, now, true)
}

func (r *accountRepository) IntelligenceScheduleRelease(ctx context.Context, requested *service.AccountIntelligenceSchedule, message string, retry bool) error {
	client, commit, rollback, err := r.intelligenceTx(ctx)
	if err != nil {
		return err
	}
	defer rollback()
	if _, err := lockIntelligenceAccount(ctx, client, requested.AccountID); err != nil {
		return err
	}
	plan, err := lockIntelligencePlan(ctx, client, requested.AccountID)
	if err != nil {
		return err
	}
	if plan == nil || plan.Revision != requested.Revision || plan.LeaseID != requested.LeaseID {
		return nil
	}
	plan.LeaseID, plan.LeaseUntil, plan.LastError = "", nil, message
	if retry {
		plan.NextRunAt = requested.NextRunAt
	}
	if err := writeIntelligencePlan(ctx, client, plan); err != nil {
		return err
	}
	return commit()
}

// A result is completed once. Its row update, counters, ownership and routing
// outbox commit together; any failure rolls all of them back for a safe retry.
func (r *accountRepository) IntelligenceFinishScheduled(ctx context.Context, item *service.AccountIntelligenceTest) error {
	client, commit, rollback, err := r.intelligenceTx(ctx)
	if err != nil {
		return err
	}
	defer rollback()
	account, err := lockIntelligenceAccount(ctx, client, item.AccountID)
	if err != nil {
		return err
	}
	plan, err := lockIntelligencePlan(ctx, client, item.AccountID)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(item)
	if err != nil {
		return err
	}
	result, err := client.ExecContext(ctx, `UPDATE account_intelligence_tests SET status=$2,finished_at=$3,payload=$4 WHERE id=$1 AND account_id=$5 AND status='running'`, item.ID, item.Status, item.FinishedAt, string(raw), item.AccountID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return commit()
	} // Duplicate completion cannot contribute a second result.
	owned := plan != nil && item.ScheduleLeaseID != "" && plan.LeaseID == item.ScheduleLeaseID &&
		plan.Revision == item.ScheduleRevision && plan.LeaseUntil != nil && plan.LeaseUntil.After(time.Now())
	var action *bool
	if owned {
		action = service.AdvanceIntelligenceCircuit(plan, account, item, time.Now())
		plan.LeaseID, plan.LeaseUntil, plan.LastError = "", nil, item.Error
		if action != nil {
			if _, err := client.ExecContext(ctx, `UPDATE accounts SET schedulable=$2,updated_at=NOW() WHERE id=$1`, item.AccountID, *action); err != nil {
				return err
			}
			if err := enqueueSchedulerOutbox(ctx, client, service.SchedulerOutboxEventAccountChanged, &item.AccountID, nil, nil); err != nil {
				return err
			}
		}
		if err := writeIntelligencePlan(ctx, client, plan); err != nil {
			return err
		}
	}
	if err := commit(); err != nil {
		return err
	}
	if action != nil && dbent.TxFromContext(ctx) == nil {
		_ = r.syncSchedulerAccountSnapshot(ctx, item.AccountID)
	}
	return nil
}

func createIntelligenceDefault(ctx context.Context, client *dbent.Client, account *service.Account) error {
	if account.Platform != service.PlatformOpenAI {
		return nil
	}
	plan := service.NewOpenAIIntelligenceSchedule(account.ID, time.Now())
	raw, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	_, err = client.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES($1,$2,NOW()) ON CONFLICT(key) DO NOTHING`, intelligenceScheduleKey(account.ID), string(raw))
	return err
}

// Metadata/import refreshes must not turn an IQ-owned pause back on using a
// stale Account snapshot. Explicit toggles use SetSchedulable instead.
func preserveIntelligencePause(ctx context.Context, client *dbent.Client, account *service.Account) error {
	plan, err := lockIntelligencePlan(ctx, client, account.ID)
	if err != nil {
		return err
	}
	if plan == nil {
		return nil
	}
	rows, err := client.QueryContext(ctx, `SELECT schedulable FROM accounts WHERE id=$1`, account.ID)
	if err != nil {
		return err
	}
	if !rows.Next() {
		err := rows.Err()
		rows.Close()
		return err
	}
	var current bool
	err = rows.Scan(&current)
	rows.Close()
	if err != nil {
		return err
	}
	if !current {
		account.Schedulable = false // Includes an explicit manual stop since this snapshot was read.
	} else if !account.Schedulable {
		// An external import/metadata writer is introducing a new stop reason.
		return clearIntelligencePlan(ctx, client, account.ID)
	}
	return nil
}
