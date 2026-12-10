package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type riskDistillRepository struct {
	db *sql.DB
}

func NewRiskDistillRepository(db *sql.DB) service.RiskDistillRepository {
	return &riskDistillRepository{db: db}
}

func (r *riskDistillRepository) CreateLog(ctx context.Context, entry *service.RiskDistillLog) error {
	if r == nil || r.db == nil || entry == nil {
		return nil
	}
	createdAt := entry.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	stage := strings.TrimSpace(entry.RequestStage)
	if stage == "" {
		stage = "http"
	}
	err := r.db.QueryRowContext(ctx, `
INSERT INTO risk_distill_logs (
    request_id, user_id, user_email, api_key_id, api_key_name,
    group_id, group_name, endpoint, provider, protocol, model,
    mode, action, layer, category, detail, strike, strike_count,
    auto_disposed, coding_agent, base64_expanded, request_stage,
    input_excerpt, created_at
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,
    $12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24
) RETURNING id`,
		strings.TrimSpace(entry.RequestID),
		entry.UserID,
		strings.TrimSpace(entry.UserEmail),
		entry.APIKeyID,
		strings.TrimSpace(entry.APIKeyName),
		entry.GroupID,
		strings.TrimSpace(entry.GroupName),
		strings.TrimSpace(entry.Endpoint),
		strings.TrimSpace(entry.Provider),
		strings.TrimSpace(entry.Protocol),
		strings.TrimSpace(entry.Model),
		strings.TrimSpace(entry.Mode),
		strings.TrimSpace(entry.Action),
		strings.TrimSpace(entry.Layer),
		strings.TrimSpace(entry.Category),
		strings.TrimSpace(entry.Detail),
		entry.Strike,
		entry.StrikeCount,
		entry.AutoDisposed,
		entry.CodingAgent,
		entry.Base64Expanded,
		stage,
		entry.InputExcerpt,
		createdAt,
	).Scan(&entry.ID)
	if err != nil {
		return fmt.Errorf("insert risk distill log: %w", err)
	}
	return nil
}

func (r *riskDistillRepository) ListLogs(ctx context.Context, filter service.RiskDistillLogFilter) ([]service.RiskDistillLog, int64, error) {
	if r == nil || r.db == nil {
		return nil, 0, errors.New("risk distill repository is unavailable")
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	where := []string{"1=1"}
	args := make([]any, 0, 8)
	add := func(expr string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(expr, len(args)))
	}

	switch strings.ToLower(strings.TrimSpace(filter.Action)) {
	case "", "all":
	case "blocked":
		where = append(where, "action IN ('distill_block', 'hard_policy_block')")
	case "observed":
		where = append(where, "action = 'risk_distill_observe'")
	default:
		add("action = $%d", strings.ToLower(strings.TrimSpace(filter.Action)))
	}
	if layer := strings.TrimSpace(filter.Layer); layer != "" {
		add("layer = $%d", layer)
	}
	if category := strings.TrimSpace(filter.Category); category != "" {
		add("category = $%d", category)
	}
	if filter.UserID != nil && *filter.UserID > 0 {
		add("user_id = $%d", *filter.UserID)
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		like := "%" + q + "%"
		args = append(args, like)
		idx := len(args)
		where = append(where, fmt.Sprintf("(user_email ILIKE $%d OR api_key_name ILIKE $%d OR model ILIKE $%d OR layer ILIKE $%d OR detail ILIKE $%d OR request_id ILIKE $%d)", idx, idx, idx, idx, idx, idx))
	}

	whereSQL := strings.Join(where, " AND ")
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM risk_distill_logs WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count risk distill logs: %w", err)
	}
	if total == 0 {
		return []service.RiskDistillLog{}, 0, nil
	}

	offset := (page - 1) * pageSize
	queryArgs := append(append([]any{}, args...), pageSize, offset)
	limitIdx := len(args) + 1
	offsetIdx := len(args) + 2

	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
SELECT
    id, request_id, user_id, user_email, api_key_id, api_key_name,
    group_id, group_name, endpoint, provider, protocol, model,
    mode, action, layer, category, detail, strike, strike_count,
    auto_disposed, coding_agent, base64_expanded, request_stage,
    input_excerpt, created_at
FROM risk_distill_logs
WHERE %s
ORDER BY id DESC
LIMIT $%d OFFSET $%d`, whereSQL, limitIdx, offsetIdx), queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list risk distill logs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.RiskDistillLog, 0, pageSize)
	for rows.Next() {
		var row service.RiskDistillLog
		var userID, apiKeyID, groupID sql.NullInt64
		if err := rows.Scan(
			&row.ID, &row.RequestID, &userID, &row.UserEmail, &apiKeyID, &row.APIKeyName,
			&groupID, &row.GroupName, &row.Endpoint, &row.Provider, &row.Protocol, &row.Model,
			&row.Mode, &row.Action, &row.Layer, &row.Category, &row.Detail, &row.Strike, &row.StrikeCount,
			&row.AutoDisposed, &row.CodingAgent, &row.Base64Expanded, &row.RequestStage,
			&row.InputExcerpt, &row.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan risk distill log: %w", err)
		}
		if userID.Valid {
			v := userID.Int64
			row.UserID = &v
		}
		if apiKeyID.Valid {
			v := apiKeyID.Int64
			row.APIKeyID = &v
		}
		if groupID.Valid {
			v := groupID.Int64
			row.GroupID = &v
		}
		items = append(items, row)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *riskDistillRepository) GetLogByID(ctx context.Context, id int64) (*service.RiskDistillLog, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("risk distill repository is unavailable")
	}
	if id <= 0 {
		return nil, nil
	}
	var row service.RiskDistillLog
	var userID, apiKeyID, groupID sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
SELECT
    id, request_id, user_id, user_email, api_key_id, api_key_name,
    group_id, group_name, endpoint, provider, protocol, model,
    mode, action, layer, category, detail, strike, strike_count,
    auto_disposed, coding_agent, base64_expanded, request_stage,
    input_excerpt, created_at
FROM risk_distill_logs
WHERE id = $1`, id).Scan(
		&row.ID, &row.RequestID, &userID, &row.UserEmail, &apiKeyID, &row.APIKeyName,
		&groupID, &row.GroupName, &row.Endpoint, &row.Provider, &row.Protocol, &row.Model,
		&row.Mode, &row.Action, &row.Layer, &row.Category, &row.Detail, &row.Strike, &row.StrikeCount,
		&row.AutoDisposed, &row.CodingAgent, &row.Base64Expanded, &row.RequestStage,
		&row.InputExcerpt, &row.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get risk distill log by id: %w", err)
	}
	if userID.Valid {
		v := userID.Int64
		row.UserID = &v
	}
	if apiKeyID.Valid {
		v := apiKeyID.Int64
		row.APIKeyID = &v
	}
	if groupID.Valid {
		v := groupID.Int64
		row.GroupID = &v
	}
	return &row, nil
}

func (r *riskDistillRepository) ListUserAPIKeyIDs(ctx context.Context, userID int64) ([]int64, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("risk distill repository is unavailable")
	}
	if userID <= 0 {
		return nil, nil
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT id
FROM api_keys
WHERE user_id = $1 AND deleted_at IS NULL
ORDER BY id ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list user api keys for risk distill: %w", err)
	}
	defer func() { _ = rows.Close() }()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan user api key id for risk distill: %w", err)
		}
		if id > 0 {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *riskDistillRepository) TempBanUser(ctx context.Context, userID int64, until time.Time) (bool, error) {
	if r == nil || r.db == nil {
		return false, errors.New("risk distill repository is unavailable")
	}
	if userID <= 0 {
		return false, nil
	}
	if until.IsZero() {
		until = time.Now().UTC().Add(30 * time.Minute)
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
UPDATE users
SET status = 'disabled', risk_distill_unban_at = $2, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL AND status = 'active' AND role <> 'admin'
RETURNING id`, userID, until).Scan(&id)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("temp ban risk distill user: %w", err)
	}
	err = r.db.QueryRowContext(ctx, `
UPDATE users
SET risk_distill_unban_at = GREATEST(risk_distill_unban_at, $2), updated_at = NOW()
WHERE id = $1
  AND deleted_at IS NULL
  AND status = 'disabled'
  AND role <> 'admin'
  AND risk_distill_unban_at IS NOT NULL
RETURNING id`, userID, until).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("extend risk distill temp ban: %w", err)
	}
	return true, nil
}

func (r *riskDistillRepository) UnbanDueUsers(ctx context.Context, limit int) ([]int64, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("risk distill repository is unavailable")
	}
	if limit <= 0 {
		limit = 100
	}
	var ids []int64
	err := r.db.QueryRowContext(ctx, `
WITH due AS (
    SELECT id
    FROM users
    WHERE deleted_at IS NULL
      AND status = 'disabled'
      AND risk_distill_unban_at IS NOT NULL
      AND risk_distill_unban_at <= NOW()
    ORDER BY risk_distill_unban_at ASC
    LIMIT $1
    FOR UPDATE SKIP LOCKED
), unbanned AS (
    UPDATE users AS u
    SET status = 'active', risk_distill_unban_at = NULL, updated_at = NOW()
    FROM due
    WHERE u.id = due.id
    RETURNING u.id
)
SELECT ARRAY(SELECT id FROM unbanned)`, limit).Scan(pq.Array(&ids))
	if err != nil {
		return nil, fmt.Errorf("unban due risk distill users: %w", err)
	}
	return ids, nil
}

func (r *riskDistillRepository) DisableAPIKeyIfActive(ctx context.Context, apiKeyID int64) (string, bool, error) {
	if r == nil || r.db == nil {
		return "", false, errors.New("risk distill repository is unavailable")
	}
	if apiKeyID <= 0 {
		return "", false, nil
	}
	var credential string
	err := r.db.QueryRowContext(ctx, `
UPDATE api_keys SET status = 'disabled', updated_at = NOW()
WHERE id = $1 AND status = 'active' AND deleted_at IS NULL
RETURNING key`, apiKeyID).Scan(&credential)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("disable risk distill API key: %w", err)
	}
	return credential, true, nil
}

func (r *riskDistillRepository) DisableUserIfActive(ctx context.Context, userID int64) (bool, error) {
	if r == nil || r.db == nil {
		return false, errors.New("risk distill repository is unavailable")
	}
	if userID <= 0 {
		return false, nil
	}
	var id int64
	err := r.db.QueryRowContext(ctx, `
UPDATE users
SET status = 'disabled', risk_distill_unban_at = NULL, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL AND status = 'active' AND role <> 'admin'
RETURNING id`, userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("disable risk distill user: %w", err)
	}
	return true, nil
}
