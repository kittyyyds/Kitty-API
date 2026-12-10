package repository

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type iqPlanArgument struct {
	check func(service.AccountIntelligenceSchedule) bool
}

func (a iqPlanArgument) Match(value driver.Value) bool {
	var p service.AccountIntelligenceSchedule
	raw, ok := value.(string)
	return ok && json.Unmarshal([]byte(raw), &p) == nil && a.check(p)
}

func iqMockRepository(t *testing.T) (*accountRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	t.Cleanup(func() { require.NoError(t, mock.ExpectationsWereMet()); _ = client.Close() })
	return newAccountRepositoryWithSQL(client, db, nil), mock
}

func iqExpectAccount(mock sqlmock.Sqlmock, schedulable bool, credentials string) {
	mock.ExpectQuery(`(?s)SELECT platform,type,status,schedulable.*FOR NO KEY UPDATE`).
		WithArgs(int64(27)).WillReturnRows(sqlmock.NewRows([]string{"platform", "type", "status", "schedulable", "auto_pause_on_expired", "expires_at", "credentials"}).
		AddRow("openai", "oauth", "active", schedulable, true, nil, []byte(credentials)))
}

func iqExpectPlan(mock sqlmock.Sqlmock, p *service.AccountIntelligenceSchedule) {
	raw, _ := json.Marshal(p)
	mock.ExpectQuery(`SELECT value FROM settings WHERE key=\$1 FOR UPDATE`).WithArgs(intelligenceScheduleKey(27)).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(string(raw)))
}

func TestIQAtomicResultTransaction(t *testing.T) {
	for _, mode := range []string{"pause", "rollback", "duplicate", "stale_lease", "balance_error", "manual_stop", "free_stop"} {
		t.Run(mode, func(t *testing.T) {
			r, mock := iqMockRepository(t)
			p := service.NewOpenAIIntelligenceSchedule(27, time.Now())
			p.ConsecutiveIncorrect, p.LeaseID = 3, uuid.NewString()
			until := time.Now().Add(time.Minute)
			p.LeaseUntil = &until
			now := time.Now()
			item := &service.AccountIntelligenceTest{ID: uuid.NewString(), AccountID: 27, Source: "scheduled", Kind: "candy", Model: p.Model, ReasoningEffort: "low", Status: "incorrect", ScheduleRevision: p.Revision, ScheduleLeaseID: p.LeaseID, FinishedAt: &now}
			schedulable, credentials := true, `{}`
			if mode == "stale_lease" {
				item.ScheduleLeaseID = uuid.NewString()
			}
			if mode == "balance_error" {
				item.Status, item.Error = "error", "balance_or_quota"
			}
			if mode == "manual_stop" {
				schedulable, item.Status, p.ConsecutiveIncorrect = false, "correct", 50
			}
			if mode == "free_stop" {
				schedulable, credentials, item.Status = false, `{"plan_type":"free"}`, "correct"
				p.AutoPausedByIntelligence, p.ConsecutiveCorrect = true, 3
			}
			mock.ExpectBegin()
			iqExpectAccount(mock, schedulable, credentials)
			iqExpectPlan(mock, p)
			rows := int64(1)
			if mode == "duplicate" {
				rows = 0
			}
			mock.ExpectExec(`UPDATE account_intelligence_tests SET status=`).WithArgs(item.ID, item.Status, sqlmock.AnyArg(), sqlmock.AnyArg(), int64(27)).WillReturnResult(sqlmock.NewResult(0, rows))
			if mode == "pause" || mode == "rollback" {
				mock.ExpectExec(`UPDATE accounts SET schedulable=`).WithArgs(int64(27), false).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(`(?s)INSERT INTO scheduler_outbox`).WillReturnResult(sqlmock.NewResult(1, 1))
			}
			if mode != "duplicate" && mode != "stale_lease" {
				update := mock.ExpectExec(`UPDATE settings SET value=`).WithArgs(intelligenceScheduleKey(27), iqPlanArgument{check: func(next service.AccountIntelligenceSchedule) bool {
					if next.LeaseID != "" || next.LeaseUntil != nil {
						return false
					}
					switch mode {
					case "pause", "rollback":
						return next.AutoPausedByIntelligence && next.ConsecutiveIncorrect == 4
					case "balance_error":
						return !next.AutoPausedByIntelligence && next.ConsecutiveIncorrect == 3 && next.LastError == "balance_or_quota"
					case "manual_stop":
						return !next.AutoPausedByIntelligence && next.ConsecutiveCorrect == 0
					case "free_stop":
						return next.AutoPausedByIntelligence && next.ConsecutiveCorrect == 4
					}
					return false
				}})
				if mode == "rollback" {
					update.WillReturnError(errors.New("persistence failed"))
				} else {
					update.WillReturnResult(sqlmock.NewResult(0, 1))
				}
			}
			if mode == "rollback" {
				mock.ExpectRollback()
			} else {
				mock.ExpectCommit()
			}
			err := r.IntelligenceFinishScheduled(context.Background(), item)
			if mode == "rollback" {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestIQManualStopAtomicFenceEvenWhenAlreadyStopped(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "commit", true: "rollback"}[fail], func(t *testing.T) {
			r, mock := iqMockRepository(t)
			p := service.NewOpenAIIntelligenceSchedule(27, time.Now())
			p.AutoPausedByIntelligence, p.ConsecutiveCorrect, p.LeaseID = true, 3, uuid.NewString()
			mock.ExpectBegin()
			iqExpectAccount(mock, false, `{}`)
			mock.ExpectExec(`UPDATE accounts SET schedulable=`).WithArgs(int64(27), false).WillReturnResult(sqlmock.NewResult(0, 1))
			iqExpectPlan(mock, p)
			update := mock.ExpectExec(`UPDATE settings SET value=`).WithArgs(intelligenceScheduleKey(27), iqPlanArgument{check: func(next service.AccountIntelligenceSchedule) bool {
				return next.Revision == p.Revision+1 && !next.AutoPausedByIntelligence && next.ConsecutiveCorrect == 0 && next.ConsecutiveIncorrect == 0 && next.LeaseID == ""
			}})
			if fail {
				update.WillReturnError(errors.New("fence failed"))
				mock.ExpectRollback()
			} else {
				update.WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(`(?s)INSERT INTO scheduler_outbox`).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			}
			err := r.SetSchedulable(context.Background(), 27, false)
			if fail {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
