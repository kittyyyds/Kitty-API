package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/announcement"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type announcementRepository struct {
	_client *dbent.Client
	db      *sql.DB
}

func NewAnnouncementRepository(client *dbent.Client, db *sql.DB) service.AnnouncementRepository {
	return &announcementRepository{_client: client, db: db}
}

func normalizeRepoAnnouncementCategory(raw string) string {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case service.AnnouncementCategoryPricing:
		return service.AnnouncementCategoryPricing
	case service.AnnouncementCategoryModel:
		return service.AnnouncementCategoryModel
	default:
		return service.AnnouncementCategorySystem
	}
}

func (r *announcementRepository) Create(ctx context.Context, a *service.Announcement) error {
	if r.db == nil {
		return errors.New("database unavailable")
	}
	cat := normalizeRepoAnnouncementCategory(a.Category)
	a.Category = cat
	targetingBytes, err := json.Marshal(a.Targeting)
	if err != nil {
		return err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if a.IsPinned {
		if _, err := tx.ExecContext(ctx, `UPDATE announcements SET is_pinned = FALSE WHERE is_pinned = TRUE`); err != nil {
			return err
		}
	}
	if a.IsCategoryPinned {
		if _, err := tx.ExecContext(ctx, `UPDATE announcements SET is_category_pinned = FALSE WHERE category = $1 AND is_category_pinned = TRUE`, cat); err != nil {
			return err
		}
	}

	err = tx.QueryRowContext(
		ctx,
		`INSERT INTO announcements (
			title, content, category, status, notify_mode, is_pinned, is_category_pinned,
			targeting, starts_at, ends_at, created_by, updated_by, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8::jsonb, $9, $10, $11, $12, NOW(), NOW()
		) RETURNING id, created_at, updated_at`,
		a.Title, a.Content, cat, a.Status, a.NotifyMode, a.IsPinned, a.IsCategoryPinned,
		string(targetingBytes), a.StartsAt, a.EndsAt, a.CreatedBy, a.UpdatedBy,
	).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *announcementRepository) GetByID(ctx context.Context, id int64) (*service.Announcement, error) {
	if r.db == nil {
		return nil, errors.New("database unavailable")
	}
	row := r.db.QueryRowContext(ctx, `
		SELECT a.id, a.title, a.content, a.category, a.status, a.notify_mode,
			   a.is_pinned, a.is_category_pinned,
			   COALESCE((SELECT COUNT(*) FROM announcement_reads ar WHERE ar.announcement_id = a.id), 0) AS read_count,
			   a.targeting, a.starts_at, a.ends_at, a.created_by, a.updated_by, a.created_at, a.updated_at
		FROM announcements a
		WHERE a.id = $1
	`, id)
	item, err := scanAnnouncement(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrAnnouncementNotFound
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *announcementRepository) Update(ctx context.Context, a *service.Announcement) error {
	if r.db == nil {
		return errors.New("database unavailable")
	}
	cat := normalizeRepoAnnouncementCategory(a.Category)
	a.Category = cat
	targetingBytes, err := json.Marshal(a.Targeting)
	if err != nil {
		return err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if a.IsPinned {
		if _, err := tx.ExecContext(ctx, `UPDATE announcements SET is_pinned = FALSE WHERE id <> $1 AND is_pinned = TRUE`, a.ID); err != nil {
			return err
		}
	}
	if a.IsCategoryPinned {
		if _, err := tx.ExecContext(ctx, `UPDATE announcements SET is_category_pinned = FALSE WHERE id <> $1 AND category = $2 AND is_category_pinned = TRUE`, a.ID, cat); err != nil {
			return err
		}
	}

	err = tx.QueryRowContext(
		ctx,
		`UPDATE announcements
		 SET title = $2,
		     content = $3,
		     category = $4,
		     status = $5,
		     notify_mode = $6,
		     is_pinned = $7,
		     is_category_pinned = $8,
		     targeting = $9::jsonb,
		     starts_at = $10,
		     ends_at = $11,
		     created_by = $12,
		     updated_by = $13,
		     updated_at = NOW()
		 WHERE id = $1
		 RETURNING updated_at`,
		a.ID, a.Title, a.Content, cat, a.Status, a.NotifyMode, a.IsPinned, a.IsCategoryPinned,
		string(targetingBytes), a.StartsAt, a.EndsAt, a.CreatedBy, a.UpdatedBy,
	).Scan(&a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrAnnouncementNotFound
	}
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *announcementRepository) Delete(ctx context.Context, id int64) error {
	if r.db == nil {
		return errors.New("database unavailable")
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM announcements WHERE id = $1`, id)
	return err
}

func (r *announcementRepository) ToggleGlobalPin(ctx context.Context, id int64, actorID *int64) (*service.AnnouncementPinResult, error) {
	if r.db == nil {
		return nil, errors.New("database unavailable")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var currentlyPinned bool
	if err := tx.QueryRowContext(ctx, `SELECT is_pinned FROM announcements WHERE id = $1 FOR UPDATE`, id).Scan(&currentlyPinned); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrAnnouncementNotFound
		}
		return nil, err
	}

	nextPinned := !currentlyPinned
	var replacedID sql.NullInt64
	if nextPinned {
		_ = tx.QueryRowContext(ctx, `SELECT id FROM announcements WHERE is_pinned = TRUE AND id <> $1 LIMIT 1`, id).Scan(&replacedID)
		if _, err := tx.ExecContext(ctx, `UPDATE announcements SET is_pinned = FALSE WHERE is_pinned = TRUE AND id <> $1`, id); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE announcements SET is_pinned = $2, updated_by = COALESCE($3, updated_by), updated_at = NOW() WHERE id = $1`,
		id, nextPinned, actorID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	updated, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := &service.AnnouncementPinResult{Announcement: updated}
	if replacedID.Valid && replacedID.Int64 > 0 {
		v := replacedID.Int64
		res.ReplacedAnnouncementID = &v
	}
	return res, nil
}

func (r *announcementRepository) ToggleCategoryPin(ctx context.Context, id int64, actorID *int64) (*service.AnnouncementPinResult, error) {
	if r.db == nil {
		return nil, errors.New("database unavailable")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var category string
	var currentlyPinned bool
	if err := tx.QueryRowContext(ctx, `SELECT category, is_category_pinned FROM announcements WHERE id = $1 FOR UPDATE`, id).Scan(&category, &currentlyPinned); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrAnnouncementNotFound
		}
		return nil, err
	}

	nextPinned := !currentlyPinned
	var replacedID sql.NullInt64
	if nextPinned {
		_ = tx.QueryRowContext(ctx, `SELECT id FROM announcements WHERE category = $1 AND is_category_pinned = TRUE AND id <> $2 LIMIT 1`, category, id).Scan(&replacedID)
		if _, err := tx.ExecContext(ctx, `UPDATE announcements SET is_category_pinned = FALSE WHERE category = $1 AND is_category_pinned = TRUE AND id <> $2`, category, id); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE announcements SET is_category_pinned = $2, updated_by = COALESCE($3, updated_by), updated_at = NOW() WHERE id = $1`,
		id, nextPinned, actorID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	updated, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := &service.AnnouncementPinResult{Announcement: updated}
	if replacedID.Valid && replacedID.Int64 > 0 {
		v := replacedID.Int64
		res.ReplacedAnnouncementID = &v
	}
	return res, nil
}

func (r *announcementRepository) Stats(ctx context.Context) (*service.AnnouncementStats, error) {
	if r.db == nil {
		return &service.AnnouncementStats{}, nil
	}
	var st service.AnnouncementStats
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (
				WHERE status = 'active'
				  AND (starts_at IS NULL OR starts_at <= NOW())
				  AND (ends_at IS NULL OR ends_at > NOW())
			) AS active,
			COUNT(*) FILTER (WHERE is_pinned = TRUE) AS global_pinned,
			COUNT(*) FILTER (WHERE is_category_pinned = TRUE) AS category_pinned
		FROM announcements
	`).Scan(&st.Total, &st.Active, &st.GlobalPinned, &st.CategoryPinned)
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (r *announcementRepository) List(
	ctx context.Context,
	params pagination.PaginationParams,
	filters service.AnnouncementListFilters,
) ([]service.Announcement, *pagination.PaginationResult, error) {
	if r.db == nil {
		return nil, nil, errors.New("database unavailable")
	}
	conds := make([]string, 0, 3)
	args := make([]any, 0, 5)
	if filters.Status != "" {
		args = append(args, filters.Status)
		conds = append(conds, fmt.Sprintf("a.status = $%d", len(args)))
	}
	if filters.Category != "" {
		args = append(args, filters.Category)
		conds = append(conds, fmt.Sprintf("a.category = $%d", len(args)))
	}
	if filters.Search != "" {
		args = append(args, "%"+filters.Search+"%")
		conds = append(conds, fmt.Sprintf("(a.title ILIKE $%d OR a.content ILIKE $%d)", len(args), len(args)))
	}

	whereClause := ""
	if len(conds) > 0 {
		whereClause = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM announcements a %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, nil, err
	}

	orderExpr := announcementListOrderSQL(params)
	args = append(args, params.Limit(), params.Offset())
	listSQL := fmt.Sprintf(`
		SELECT a.id, a.title, a.content, a.category, a.status, a.notify_mode,
		       a.is_pinned, a.is_category_pinned,
		       COALESCE(rc.cnt, 0) AS read_count,
		       a.targeting, a.starts_at, a.ends_at, a.created_by, a.updated_by, a.created_at, a.updated_at
		FROM announcements a
		LEFT JOIN (
			SELECT announcement_id, COUNT(*) AS cnt
			FROM announcement_reads
			GROUP BY announcement_id
		) rc ON rc.announcement_id = a.id
		%s
		ORDER BY a.is_pinned DESC, a.is_category_pinned DESC, %s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderExpr, len(args)-1, len(args))

	rows, err := r.db.QueryContext(ctx, listSQL, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	out := make([]service.Announcement, 0)
	for rows.Next() {
		item, scanErr := scanAnnouncement(rows)
		if scanErr != nil {
			return nil, nil, scanErr
		}
		out = append(out, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return out, paginationResultFromTotal(total, params), nil
}

func announcementListOrder(params pagination.PaginationParams) (string, string) {
	sortBy := strings.ToLower(strings.TrimSpace(params.SortBy))
	sortOrder := params.NormalizedSortOrder(pagination.SortOrderDesc)

	switch sortBy {
	case "title":
		return announcement.FieldTitle, sortOrder
	case "status":
		return announcement.FieldStatus, sortOrder
	case "category":
		return "category", sortOrder
	case "notify_mode":
		return announcement.FieldNotifyMode, sortOrder
	case "starts_at":
		return announcement.FieldStartsAt, sortOrder
	case "ends_at":
		return announcement.FieldEndsAt, sortOrder
	case "id":
		return announcement.FieldID, sortOrder
	case "", "created_at":
		return announcement.FieldCreatedAt, sortOrder
	default:
		return announcement.FieldCreatedAt, pagination.SortOrderDesc
	}
}

func announcementListOrderSQL(params pagination.PaginationParams) string {
	field, sortOrder := announcementListOrder(params)
	dir := "DESC"
	if sortOrder == pagination.SortOrderAsc {
		dir = "ASC"
	}
	if field == announcement.FieldID {
		return fmt.Sprintf("a.id %s", dir)
	}
	return fmt.Sprintf("a.%s %s, a.id %s", field, dir, dir)
}

func (r *announcementRepository) ListActive(ctx context.Context, now time.Time) ([]service.Announcement, error) {
	if r.db == nil {
		return nil, errors.New("database unavailable")
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.title, a.content, a.category, a.status, a.notify_mode,
		       a.is_pinned, a.is_category_pinned, 0 AS read_count,
		       a.targeting, a.starts_at, a.ends_at, a.created_by, a.updated_by, a.created_at, a.updated_at
		FROM announcements a
		WHERE a.status = $1
		  AND (a.starts_at IS NULL OR a.starts_at <= $2)
		  AND (a.ends_at IS NULL OR a.ends_at > $2)
		ORDER BY a.is_pinned DESC, a.is_category_pinned DESC, a.id DESC
		LIMIT 200
	`, service.AnnouncementStatusActive, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]service.Announcement, 0)
	for rows.Next() {
		item, scanErr := scanAnnouncement(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

type announcementRowScanner interface {
	Scan(dest ...any) error
}

func scanAnnouncement(scanner announcementRowScanner) (*service.Announcement, error) {
	var (
		item             service.Announcement
		rawTargeting     []byte
		startsAt, endsAt sql.NullTime
		createdBy        sql.NullInt64
		updatedBy        sql.NullInt64
	)
	if err := scanner.Scan(
		&item.ID,
		&item.Title,
		&item.Content,
		&item.Category,
		&item.Status,
		&item.NotifyMode,
		&item.IsPinned,
		&item.IsCategoryPinned,
		&item.ReadCount,
		&rawTargeting,
		&startsAt,
		&endsAt,
		&createdBy,
		&updatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if len(rawTargeting) > 0 {
		_ = json.Unmarshal(rawTargeting, &item.Targeting)
	}
	if startsAt.Valid {
		t := startsAt.Time
		item.StartsAt = &t
	}
	if endsAt.Valid {
		t := endsAt.Time
		item.EndsAt = &t
	}
	if createdBy.Valid {
		v := createdBy.Int64
		item.CreatedBy = &v
	}
	if updatedBy.Valid {
		v := updatedBy.Int64
		item.UpdatedBy = &v
	}
	item.Category = normalizeRepoAnnouncementCategory(item.Category)
	return &item, nil
}
