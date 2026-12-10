package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type announcementRepoStub struct {
	item *Announcement
}

func (s *announcementRepoStub) Create(_ context.Context, a *Announcement) error {
	s.item = a
	return nil
}

func (s *announcementRepoStub) GetByID(_ context.Context, _ int64) (*Announcement, error) {
	if s.item == nil {
		return nil, ErrAnnouncementNotFound
	}
	return s.item, nil
}

func (s *announcementRepoStub) Update(_ context.Context, a *Announcement) error {
	s.item = a
	return nil
}

func (*announcementRepoStub) Delete(context.Context, int64) error {
	return nil
}

func (*announcementRepoStub) List(context.Context, pagination.PaginationParams, AnnouncementListFilters) ([]Announcement, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (*announcementRepoStub) ListActive(context.Context, time.Time) ([]Announcement, error) {
	return nil, nil
}

func (s *announcementRepoStub) ToggleGlobalPin(_ context.Context, id int64, _ *int64) (*AnnouncementPinResult, error) {
	if s.item == nil || s.item.ID != id {
		return nil, ErrAnnouncementNotFound
	}
	s.item.IsPinned = !s.item.IsPinned
	return &AnnouncementPinResult{Announcement: s.item}, nil
}

func (s *announcementRepoStub) ToggleCategoryPin(_ context.Context, id int64, _ *int64) (*AnnouncementPinResult, error) {
	if s.item == nil || s.item.ID != id {
		return nil, ErrAnnouncementNotFound
	}
	s.item.IsCategoryPinned = !s.item.IsCategoryPinned
	return &AnnouncementPinResult{Announcement: s.item}, nil
}

func (*announcementRepoStub) Stats(context.Context) (*AnnouncementStats, error) {
	return &AnnouncementStats{}, nil
}

func TestAnnouncementServiceCreateRejectsEqualStartEndTimes(t *testing.T) {
	repo := &announcementRepoStub{}
	svc := NewAnnouncementService(repo, nil, nil, nil)
	now := time.Unix(1776790020, 0)

	_, err := svc.Create(context.Background(), &CreateAnnouncementInput{
		Title:      "公告",
		Content:    "内容",
		Status:     AnnouncementStatusActive,
		NotifyMode: AnnouncementNotifyModePopup,
		StartsAt:   &now,
		EndsAt:     &now,
	})
	require.ErrorIs(t, err, ErrAnnouncementInvalidSchedule)
}

func TestAnnouncementServiceUpdateRejectsEqualStartEndTimes(t *testing.T) {
	repo := &announcementRepoStub{
		item: &Announcement{
			ID:         1,
			Title:      "公告",
			Content:    "内容",
			Status:     AnnouncementStatusActive,
			NotifyMode: AnnouncementNotifyModePopup,
		},
	}
	svc := NewAnnouncementService(repo, nil, nil, nil)
	now := time.Unix(1776790020, 0)
	startsAt := &now
	endsAt := &now

	_, err := svc.Update(context.Background(), 1, &UpdateAnnouncementInput{
		StartsAt: &startsAt,
		EndsAt:   &endsAt,
	})
	require.ErrorIs(t, err, ErrAnnouncementInvalidSchedule)
}

func TestAnnouncementServiceCategoryAndPin(t *testing.T) {
	ctx := context.Background()
	repo := &announcementRepoStub{}
	svc := NewAnnouncementService(repo, nil, nil, nil)

	_, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:    "Bad",
		Content:  "Body",
		Category: "unknown_cat",
	})
	require.ErrorIs(t, err, ErrAnnouncementInvalidCategory)

	created, err := svc.Create(ctx, &CreateAnnouncementInput{
		Title:            "Model Release",
		Content:          "Claude 5",
		Category:         "model",
		Status:           AnnouncementStatusActive,
		IsPinned:         true,
		IsCategoryPinned: true,
	})
	require.NoError(t, err)
	require.Equal(t, AnnouncementCategoryModel, created.Category)
	require.True(t, created.IsPinned)
	require.True(t, created.IsCategoryPinned)
	created.ID = 10

	res, err := svc.TogglePin(ctx, 10, nil)
	require.NoError(t, err)
	require.False(t, res.Announcement.IsPinned)

	res2, err := svc.ToggleCategoryPin(ctx, 10, nil)
	require.NoError(t, err)
	require.False(t, res2.Announcement.IsCategoryPinned)
}
