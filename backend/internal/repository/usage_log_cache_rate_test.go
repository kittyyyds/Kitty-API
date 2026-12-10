package repository

import (
	"context"
	"database/sql"
	"math"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestNullableCacheHitRate(t *testing.T) {
	require.Nil(t, nullableCacheHitRate(sql.NullFloat64{Valid: false}))
	require.Nil(t, nullableCacheHitRate(sql.NullFloat64{Float64: math.NaN(), Valid: true}))
	require.Nil(t, nullableCacheHitRate(sql.NullFloat64{Float64: math.Inf(1), Valid: true}))

	zero := nullableCacheHitRate(sql.NullFloat64{Float64: 0, Valid: true})
	require.NotNil(t, zero)
	require.Equal(t, 0.0, *zero)

	clampedLow := nullableCacheHitRate(sql.NullFloat64{Float64: -0.1, Valid: true})
	require.NotNil(t, clampedLow)
	require.Equal(t, 0.0, *clampedLow)

	clampedHigh := nullableCacheHitRate(sql.NullFloat64{Float64: 1.0001, Valid: true})
	require.NotNil(t, clampedHigh)
	require.Equal(t, 1.0, *clampedHigh)

	mid := nullableCacheHitRate(sql.NullFloat64{Float64: 0.875, Valid: true})
	require.NotNil(t, mid)
	require.InDelta(t, 0.875, *mid, 1e-9)
}

func TestUsageLogRepositoryGetUsageTrendFromAggregatesUsesPreaggregatedCacheHitRate(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	start := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)cache_eligible_read_tokens::double precision / NULLIF\(cache_eligible_prompt_tokens, 0\) as cache_hit_rate.*FROM usage_dashboard_hourly`).
		WithArgs(start, end).
		WillReturnRows(sqlmock.NewRows([]string{
			"date", "requests", "input_tokens", "output_tokens",
			"cache_creation_tokens", "cache_read_tokens", "total_tokens",
			"cost", "actual_cost", "cache_hit_rate", "cache_rate_missing",
		}).
			AddRow("2026-12-02 10:00", int64(12), int64(200), int64(50), int64(100), int64(700), int64(1050), 1.0, 0.8, 0.7, false).
			AddRow("2026-12-02 11:00", int64(2), int64(50), int64(10), int64(0), int64(0), int64(60), 0.1, 0.1, nil, false))

	trend, err := repo.GetUsageTrendWithUsageFilters(context.Background(), start, end, "hour", usagestats.UsageLogFilters{})
	require.NoError(t, err)
	require.Len(t, trend, 2)
	require.NotNil(t, trend[0].CacheHitRate)
	require.InDelta(t, 0.7, *trend[0].CacheHitRate, 1e-9)
	require.Nil(t, trend[1].CacheHitRate)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepositoryGetUsageTrendFromAggregatesOverlaysMissingBuckets(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	start := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)FROM usage_dashboard_daily`).
		WithArgs(start, end).
		WillReturnRows(sqlmock.NewRows([]string{
			"date", "requests", "input_tokens", "output_tokens",
			"cache_creation_tokens", "cache_read_tokens", "total_tokens",
			"cost", "actual_cost", "cache_hit_rate", "cache_rate_missing",
		}).
			AddRow("2026-11-26", int64(5), int64(100), int64(20), int64(0), int64(400), int64(520), 0.5, 0.4, nil, true).
			AddRow("2026-11-27", int64(8), int64(200), int64(30), int64(100), int64(700), int64(1030), 1.0, 0.8, nil, true).
			AddRow("2026-12-02", int64(10), int64(100), int64(50), int64(0), int64(900), int64(1050), 1.2, 1.0, 0.9, false))

	// Fallback overlay fetches only cache_hit_rate from usage_logs and patches missing buckets without dropping pre-retention rows.
	mock.ExpectQuery(`(?s)FROM usage_logs\s+WHERE created_at >= \$1 AND created_at < \$2`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"date", "cache_hit_rate"}).
			AddRow("2026-11-27", 0.7).
			AddRow("2026-12-02", 0.1)) // must NOT overwrite already-populated bucket

	trend, err := repo.GetUsageTrendWithUsageFilters(context.Background(), start, end, "day", usagestats.UsageLogFilters{})
	require.NoError(t, err)
	require.Len(t, trend, 3)
	require.Nil(t, trend[0].CacheHitRate, "pre-retention missing row stays preserved with nil rate")
	require.Equal(t, int64(5), trend[0].Requests)
	require.NotNil(t, trend[1].CacheHitRate)
	require.InDelta(t, 0.7, *trend[1].CacheHitRate, 1e-9)
	require.NotNil(t, trend[2].CacheHitRate)
	require.InDelta(t, 0.9, *trend[2].CacheHitRate, 1e-9, "already populated aggregate bucket must keep its rate")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepositoryGetUserUsageTrendByUserIDIncludesCacheHitRate(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)FILTER \(WHERE .*\) .*as cache_hit_rate.*FROM usage_logs\s+WHERE user_id = \$1`).
		WithArgs(int64(42), start, end).
		WillReturnRows(sqlmock.NewRows([]string{
			"date", "requests", "input_tokens", "output_tokens",
			"cache_creation_tokens", "cache_read_tokens", "total_tokens",
			"cost", "actual_cost", "cache_hit_rate",
		}).AddRow("2026-12-02", int64(3), int64(100), int64(40), int64(100), int64(800), int64(1040), 0.5, 0.4, 0.8))

	trend, err := repo.GetUserUsageTrendByUserID(context.Background(), 42, start, end, "day")
	require.NoError(t, err)
	require.Len(t, trend, 1)
	require.NotNil(t, trend[0].CacheHitRate)
	require.InDelta(t, 0.8, *trend[0].CacheHitRate, 1e-9)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepositoryGetGlobalStatsIncludesCacheHitRate(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := &usageLogRepository{sql: db}

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?s)as cache_hit_rate\s+FROM usage_logs\s+WHERE created_at >= \$1 AND created_at < \$2`).
		WithArgs(start, end).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_requests", "total_input_tokens", "total_output_tokens",
			"total_cache_tokens", "total_cost", "total_actual_cost", "avg_duration_ms", "cache_hit_rate",
		}).AddRow(int64(10), int64(200), int64(100), int64(800), 1.5, 1.2, 120.0, 0.8))

	stats, err := repo.GetGlobalStats(context.Background(), start, end)
	require.NoError(t, err)
	require.NotNil(t, stats.CacheHitRate)
	require.InDelta(t, 0.8, *stats.CacheHitRate, 1e-9)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDashboardAggregationBackfillMissingCacheRateMetrics_NoOpWhenPopulated(t *testing.T) {
	db, mock := newSQLMock(t)
	repo := newDashboardAggregationRepositoryWithSQL(db)

	mock.ExpectQuery(`SELECT MIN\(bucket_start\), MAX\(bucket_start\) FROM usage_dashboard_hourly WHERE cache_eligible_prompt_tokens IS NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"min", "max"}).AddRow(nil, nil))
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM usage_dashboard_daily WHERE cache_eligible_prompt_tokens IS NULL\)`).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	require.NoError(t, repo.BackfillMissingCacheRateMetrics(context.Background()))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDashboardCacheHitRateMigrationRegistered(t *testing.T) {
	const migrationName = "959_kitty_dashboard_cache_hit_rate.sql"
	raw, err := migrations.FS.ReadFile(migrationName)
	require.NoError(t, err)
	nonTx, err := validateMigrationExecutionMode(migrationName, string(raw))
	require.NoError(t, err)
	require.False(t, nonTx, "ALTER TABLE ADD COLUMN runs inside a transaction")
	sqlText := string(raw)
	require.Contains(t, sqlText, "usage_dashboard_hourly")
	require.Contains(t, sqlText, "usage_dashboard_daily")
	require.Contains(t, sqlText, "cache_eligible_read_tokens")
	require.Contains(t, sqlText, "cache_eligible_prompt_tokens")
}
