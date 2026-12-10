package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type jevModerationRepository struct {
	db *sql.DB
}

func NewJevModerationRepository(db *sql.DB) service.JevModerationRepository {
	return &jevModerationRepository{db: db}
}

func (r *jevModerationRepository) CreateLog(ctx context.Context, entry *service.JevModerationLog) error {
	if r == nil || r.db == nil || entry == nil {
		return nil
	}
	createdAt := entry.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	scoresJSON := []byte("{}")
	if len(entry.QuestionScores) > 0 {
		if encoded, err := json.Marshal(entry.QuestionScores); err == nil {
			scoresJSON = encoded
		}
	}
	err := r.db.QueryRowContext(ctx, `
INSERT INTO jev_moderation_logs (
    request_id, user_id, user_email, api_key_id, api_key_name,
    group_id, group_name, endpoint, provider, protocol, model,
    engine, mode, action, flagged, near_miss, hit_question_id, hit_category,
    lowest_score, threshold, question_scores, input_excerpt, evidence_quote,
    reason, upstream_latency_ms, key_masked, error, created_at
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,
    $12,$13,$14,$15,$16,$17,$18,$19,$20,$21::jsonb,$22,$23,$24,$25,$26,$27,$28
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
		strings.TrimSpace(entry.Engine),
		strings.TrimSpace(entry.Mode),
		strings.TrimSpace(entry.Action),
		entry.Flagged,
		entry.NearMiss,
		strings.TrimSpace(entry.HitQuestionID),
		strings.TrimSpace(entry.HitCategory),
		entry.LowestScore,
		entry.Threshold,
		string(scoresJSON),
		entry.InputExcerpt,
		strings.TrimSpace(entry.EvidenceQuote),
		strings.TrimSpace(entry.Reason),
		entry.UpstreamLatencyMS,
		strings.TrimSpace(entry.KeyMasked),
		strings.TrimSpace(entry.Error),
		createdAt,
	).Scan(&entry.ID)
	if err != nil {
		return fmt.Errorf("insert jev moderation log: %w", err)
	}
	return nil
}

func (r *jevModerationRepository) ListLogs(ctx context.Context, filter service.JevModerationLogFilter) ([]service.JevModerationLog, int64, error) {
	if r == nil || r.db == nil {
		return nil, 0, errors.New("jev moderation repository is unavailable")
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

	if action := strings.ToLower(strings.TrimSpace(filter.Action)); action != "" && action != "all" {
		add("action = $%d", action)
	}
	if qid := strings.TrimSpace(filter.HitQuestionID); qid != "" {
		add("hit_question_id = $%d", qid)
	}
	if filter.Flagged != nil {
		add("flagged = $%d", *filter.Flagged)
	}
	if filter.UserID != nil && *filter.UserID > 0 {
		add("user_id = $%d", *filter.UserID)
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		like := "%" + q + "%"
		args = append(args, like)
		idx := len(args)
		where = append(where, fmt.Sprintf("(request_id ILIKE $%d OR user_email ILIKE $%d OR api_key_name ILIKE $%d OR group_name ILIKE $%d OR model ILIKE $%d OR hit_question_id ILIKE $%d OR hit_category ILIKE $%d OR reason ILIKE $%d)", idx, idx, idx, idx, idx, idx, idx, idx))
	}

	whereSQL := strings.Join(where, " AND ")
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM jev_moderation_logs WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count jev moderation logs: %w", err)
	}
	if total == 0 {
		return []service.JevModerationLog{}, 0, nil
	}

	offset := (page - 1) * pageSize
	argsWithPage := append(append([]any{}, args...), pageSize, offset)
	query := fmt.Sprintf(`
SELECT id, request_id, user_id, user_email, api_key_id, api_key_name,
       group_id, group_name, endpoint, provider, protocol, model,
       engine, mode, action, flagged, near_miss, hit_question_id, hit_category,
       lowest_score, threshold, question_scores, input_excerpt, evidence_quote,
       reason, upstream_latency_ms, key_masked, error, created_at
FROM jev_moderation_logs
WHERE %s
ORDER BY created_at DESC, id DESC
LIMIT $%d OFFSET $%d`, whereSQL, len(args)+1, len(args)+2)

	rows, err := r.db.QueryContext(ctx, query, argsWithPage...)
	if err != nil {
		return nil, 0, fmt.Errorf("list jev moderation logs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]service.JevModerationLog, 0, pageSize)
	for rows.Next() {
		item, err := scanJevModerationLog(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate jev moderation logs: %w", err)
	}
	return items, total, nil
}

func (r *jevModerationRepository) GetLogByID(ctx context.Context, id int64) (*service.JevModerationLog, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("jev moderation repository is unavailable")
	}
	row := r.db.QueryRowContext(ctx, `
SELECT id, request_id, user_id, user_email, api_key_id, api_key_name,
       group_id, group_name, endpoint, provider, protocol, model,
       engine, mode, action, flagged, near_miss, hit_question_id, hit_category,
       lowest_score, threshold, question_scores, input_excerpt, evidence_quote,
       reason, upstream_latency_ms, key_masked, error, created_at
FROM jev_moderation_logs
WHERE id = $1`, id)
	item, err := scanJevModerationLog(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get jev moderation log: %w", err)
	}
	return &item, nil
}

func (r *jevModerationRepository) CountLogs(ctx context.Context) (int64, error) {
	if r == nil || r.db == nil {
		return 0, nil
	}
	var total int64
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM jev_moderation_logs").Scan(&total); err != nil {
		return 0, fmt.Errorf("count jev moderation logs: %w", err)
	}
	return total, nil
}

type jevModerationScanner interface {
	Scan(dest ...any) error
}

func scanJevModerationLog(s jevModerationScanner) (service.JevModerationLog, error) {
	var item service.JevModerationLog
	var scoresRaw []byte
	var userID, apiKeyID, groupID sql.NullInt64
	var latency sql.NullInt64
	if err := s.Scan(
		&item.ID, &item.RequestID, &userID, &item.UserEmail, &apiKeyID, &item.APIKeyName,
		&groupID, &item.GroupName, &item.Endpoint, &item.Provider, &item.Protocol, &item.Model,
		&item.Engine, &item.Mode, &item.Action, &item.Flagged, &item.NearMiss, &item.HitQuestionID, &item.HitCategory,
		&item.LowestScore, &item.Threshold, &scoresRaw, &item.InputExcerpt, &item.EvidenceQuote,
		&item.Reason, &latency, &item.KeyMasked, &item.Error, &item.CreatedAt,
	); err != nil {
		return service.JevModerationLog{}, err
	}
	if userID.Valid {
		v := userID.Int64
		item.UserID = &v
	}
	if apiKeyID.Valid {
		v := apiKeyID.Int64
		item.APIKeyID = &v
	}
	if groupID.Valid {
		v := groupID.Int64
		item.GroupID = &v
	}
	if latency.Valid {
		v := int(latency.Int64)
		item.UpstreamLatencyMS = &v
	}
	if len(scoresRaw) > 0 {
		var parsed map[string]float64
		if err := json.Unmarshal(scoresRaw, &parsed); err == nil {
			item.QuestionScores = parsed
		}
	}
	return item, nil
}
