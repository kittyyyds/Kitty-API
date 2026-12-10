package repository

import (
	"context"
	"sync/atomic"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

var studioOnlyColumnReady atomic.Bool

func (r *groupRepository) ensureStudioOnlyColumn(ctx context.Context, exec sqlExecutor) bool {
	if exec == nil {
		return false
	}
	if studioOnlyColumnReady.Load() {
		return true
	}
	if _, err := exec.ExecContext(ctx, `ALTER TABLE groups ADD COLUMN IF NOT EXISTS studio_only BOOLEAN NOT NULL DEFAULT FALSE`); err != nil {
		logger.LegacyPrintf("repository.group", "[StudioOnly] ensure column failed: %v", err)
		return false
	}
	studioOnlyColumnReady.Store(true)
	return true
}

func (r *groupRepository) saveStudioOnly(ctx context.Context, exec sqlExecutor, groupID int64, studioOnly bool) error {
	if exec == nil || groupID <= 0 {
		return nil
	}
	if !r.ensureStudioOnlyColumn(ctx, exec) {
		return nil
	}
	_, err := exec.ExecContext(ctx, `UPDATE groups SET studio_only = $1 WHERE id = $2`, studioOnly, groupID)
	return err
}

func (r *groupRepository) hydrateStudioOnly(ctx context.Context, groups []service.Group) {
	if r == nil || r.sql == nil || len(groups) == 0 {
		return
	}
	if !r.ensureStudioOnlyColumn(ctx, r.sql) {
		return
	}
	ids := make([]int64, 0, len(groups))
	for i := range groups {
		if groups[i].ID > 0 {
			ids = append(ids, groups[i].ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	rows, err := r.sql.QueryContext(ctx, `SELECT id, studio_only FROM groups WHERE id = ANY($1)`, pq.Array(ids))
	if err != nil {
		logger.LegacyPrintf("repository.group", "[StudioOnly] hydrate query failed: %v", err)
		return
	}
	defer func() { _ = rows.Close() }()

	flags := make(map[int64]bool, len(ids))
	for rows.Next() {
		var id int64
		var flag bool
		if scanErr := rows.Scan(&id, &flag); scanErr != nil {
			continue
		}
		flags[id] = flag
	}
	for i := range groups {
		if flag, ok := flags[groups[i].ID]; ok {
			groups[i].StudioOnly = flag
		}
	}
}

func (r *groupRepository) hydrateStudioOnlyOne(ctx context.Context, g *service.Group) {
	if g == nil || g.ID <= 0 || r == nil || r.sql == nil {
		return
	}
	if !r.ensureStudioOnlyColumn(ctx, r.sql) {
		return
	}
	rows, err := r.sql.QueryContext(ctx, `SELECT studio_only FROM groups WHERE id = $1`, g.ID)
	if err != nil {
		return
	}
	defer func() { _ = rows.Close() }()
	if rows.Next() {
		var flag bool
		if scanErr := rows.Scan(&flag); scanErr == nil {
			g.StudioOnly = flag
		}
	}
}
