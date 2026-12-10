package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestIsVIPOnlyModel(t *testing.T) {
	require.True(t, IsVIPOnlyModel("gpt-5.6-luna"))
	require.True(t, IsVIPOnlyModel(" GPT-5.6-LUNA "))
	require.True(t, IsVIPOnlyModel("gpt-5.6-luna-2026-07-09"))
	require.True(t, IsVIPOnlyModel("gpt5.6luna"))
	require.True(t, IsVIPOnlyModel("gpt-5.6luna-2026-07-09"))
	require.True(t, IsVIPOnlyModel("openai/gpt_5.6_luna"))
	require.False(t, IsVIPOnlyModel("gpt-5.6-lunatic"))
	require.False(t, IsVIPOnlyModel("gpt5.6lunatic"))
	require.False(t, IsVIPOnlyModel("gpt-5.6-terra"))
	require.False(t, IsVIPOnlyModel(""))
}

func TestUserCanAccessModel(t *testing.T) {
	require.True(t, UserCanAccessModel(&User{IsVIP: true}, "gpt-5.6-luna"))
	require.True(t, UserCanAccessModel(&User{}, "gpt-5.6-luna"))
	require.True(t, UserCanAccessModel(nil, "gpt-5.6-luna-2026-07-09"))
	require.True(t, UserCanAccessModel(&User{}, "gpt-5.6-sol"))
}

func TestFilterUserAccessibleModels(t *testing.T) {
	models := []string{"gpt-5.6-sol", "gpt-5.6-luna", "gpt-5.6-luna-2026-07-09", "gpt-5.6-terra"}

	require.Equal(t, models, FilterUserAccessibleModels(&User{}, models))
	require.Equal(t, models, FilterUserAccessibleModels(&User{IsVIP: true}, models))
	require.Equal(t, models, FilterUserAccessibleModels(nil, models))
	require.Equal(t, models, []string{"gpt-5.6-sol", "gpt-5.6-luna", "gpt-5.6-luna-2026-07-09", "gpt-5.6-terra"}, "input must not be modified")
}

func TestApplyLunaMinRateMultiplier(t *testing.T) {
	require.InDelta(t, 0.2, ApplyLunaMinRateMultiplier("gpt-5.6-luna", 0.1), 1e-9)
	require.InDelta(t, 0.2, ApplyLunaMinRateMultiplier("gpt-5.6-luna-2026-07-09", 0.0), 1e-9)
	require.InDelta(t, 0.2, ApplyLunaMinRateMultiplier("openai/gpt_5.6_luna", 0.19), 1e-9)
	require.InDelta(t, 0.25, ApplyLunaMinRateMultiplier("gpt-5.6-luna", 0.25), 1e-9)
	require.InDelta(t, 0.1, ApplyLunaMinRateMultiplier("gpt-5.6-sol", 0.1), 1e-9)
	require.InDelta(t, 0.1, ApplyLunaMinRateMultiplier("", 0.1), 1e-9)
	require.InDelta(t, 0.2, ApplyLunaMinRateMultiplier("gpt-6-luna", 0.1), 1e-9)
	require.InDelta(t, 0.2, ApplyLunaMinRateMultiplier("gpt-6-luna-2026-09-22", 0.05), 1e-9)
	require.InDelta(t, 0.2, ApplyLunaMinRateMultiplier("openai/gpt_6_luna", 0.19), 1e-9)
	require.InDelta(t, 0.25, ApplyLunaMinRateMultiplier("gpt-6-luna", 0.25), 1e-9)
	require.InDelta(t, 0.1, ApplyLunaMinRateMultiplier("gpt-6-sol", 0.1), 1e-9)
	require.InDelta(t, 0.1, ApplyLunaMinRateMultiplier("gpt-6-astra", 0.1), 1e-9)
	require.InDelta(t, 0.1, ApplyLunaMinRateMultiplier("gpt-6-lunatic", 0.1), 1e-9)
}

func TestApplyRequestBillingRatePolicies(t *testing.T) {
	for _, tc := range []struct {
		name       string
		models     []string
		base, want float64
	}{
		{"ordinary", []string{"gpt-5.6-sol"}, 0.1, 0.1},
		{"zero ordinary", []string{"gpt-6-sol"}, 0, 0},
		{"luna below floor", []string{"gpt-5.6-luna"}, 0.1, 0.2},
		{"luna at floor", []string{"gpt-5.6-luna"}, 0.2, 0.2},
		{"luna above floor", []string{"gpt-5.6-luna"}, 0.3, 0.3},
		{"mapped luna", []string{"public-alias", "gpt-5.6-luna"}, 0.1, 0.2},
		{"requested luna", []string{"gpt-6-luna", "upstream-model"}, 0.1, 0.2},
		{"late luna candidate", []string{"public-alias", "upstream", "gpt-6-luna-2026-09-22"}, 0, 0.2},
		{"no model", nil, 0.1, 0.1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.InDelta(t, tc.want, applyRequestBillingRatePolicies(tc.base, tc.models...), 1e-12)
		})
	}
}

type vipExecutorInvalidatorStub struct {
	invalidated []int64
}

func (s *vipExecutorInvalidatorStub) InvalidateAuthCacheByKey(ctx context.Context, key string) {}
func (s *vipExecutorInvalidatorStub) InvalidateAuthCacheByUserID(ctx context.Context, userID int64) {
	s.invalidated = append(s.invalidated, userID)
}
func (s *vipExecutorInvalidatorStub) InvalidateAuthCacheByGroupID(ctx context.Context, groupID int64) {
}

type vipExecutorUserRepoStub struct {
	UserRepository
	user        *User
	getErr      error
	setVIPCalls []int64
}

func (s *vipExecutorUserRepoStub) GetByID(ctx context.Context, id int64) (*User, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.user, nil
}

func (s *vipExecutorUserRepoStub) SetVIPIfNotSet(ctx context.Context, id int64) (bool, error) {
	s.setVIPCalls = append(s.setVIPCalls, id)
	return true, nil
}

func TestVipEnsureUpgrade(t *testing.T) {
	t.Run("upgrades when balance exceeds threshold", func(t *testing.T) {
		repo := &vipExecutorUserRepoStub{user: &User{ID: 7, Balance: 100.01}}
		invalidator := &vipExecutorInvalidatorStub{}
		executor := NewVipUpgradeExecutor(repo, invalidator)

		upgraded := executor.EnsureUpgrade(context.Background(), 7)

		require.True(t, upgraded)
		require.Equal(t, []int64{7}, repo.setVIPCalls)
		require.Equal(t, []int64{7}, invalidator.invalidated)
	})

	t.Run("upgrades at exactly the threshold", func(t *testing.T) {
		repo := &vipExecutorUserRepoStub{user: &User{ID: 8, Balance: VipBalanceThreshold}}
		invalidator := &vipExecutorInvalidatorStub{}
		executor := NewVipUpgradeExecutor(repo, invalidator)

		require.True(t, executor.EnsureUpgrade(context.Background(), 8))
		require.Equal(t, []int64{8}, repo.setVIPCalls)
		require.Equal(t, []int64{8}, invalidator.invalidated)
	})

	t.Run("skips below the threshold", func(t *testing.T) {
		repo := &vipExecutorUserRepoStub{user: &User{ID: 10, Balance: 99.99}}
		executor := NewVipUpgradeExecutor(repo, &vipExecutorInvalidatorStub{})

		require.False(t, executor.EnsureUpgrade(context.Background(), 10))
		require.Empty(t, repo.setVIPCalls)
	})

	t.Run("skips existing vip", func(t *testing.T) {
		repo := &vipExecutorUserRepoStub{user: &User{ID: 9, Balance: 200, IsVIP: true}}
		executor := NewVipUpgradeExecutor(repo, &vipExecutorInvalidatorStub{})

		require.False(t, executor.EnsureUpgrade(context.Background(), 9))
		require.Empty(t, repo.setVIPCalls)
	})
}

type vipSweepUserRepoStub struct {
	UserRepository
	upgraded      []int64
	lastThreshold float64
}

func (s *vipSweepUserRepoStub) UpgradeUsersAboveBalanceThreshold(ctx context.Context, threshold float64) ([]int64, error) {
	s.lastThreshold = threshold
	return s.upgraded, nil
}

func TestVipSweepExisting(t *testing.T) {
	sweepRepo := &vipSweepUserRepoStub{upgraded: []int64{11, 12}}
	invalidator := &vipExecutorInvalidatorStub{}
	executor := NewVipUpgradeExecutor(sweepRepo, invalidator)

	upgraded := executor.SweepExisting(context.Background())

	require.Equal(t, []int64{11, 12}, upgraded)
	require.Equal(t, VipBalanceThreshold, sweepRepo.lastThreshold)
	require.Equal(t, []int64{11, 12}, invalidator.invalidated)
}

type vipEligibilityCacheStub struct {
	BillingCache
	balances map[int64]float64
}

func (c *vipEligibilityCacheStub) GetUserBalance(ctx context.Context, userID int64) (float64, error) {
	return c.balances[userID], nil
}

func newVipEligibilityService(t *testing.T, balances map[int64]float64, executor vipUpgradeExecutorProvider) *BillingCacheService {
	t.Helper()
	svc := NewBillingCacheService(&vipEligibilityCacheStub{balances: balances}, nil, nil, nil, nil, nil, &config.Config{}, nil)
	svc.SetVipUpgradeExecutor(executor)
	t.Cleanup(svc.Stop)
	return svc
}

func TestCheckBalanceEligibilityTreatsVipLikeRegularBalance(t *testing.T) {
	tests := []struct {
		name    string
		isVIP   bool
		balance float64
		wantErr bool
	}{
		{name: "non-vip positive balance passes", isVIP: false, balance: 5},
		{name: "non-vip zero balance rejected", isVIP: false, balance: 0, wantErr: true},
		{name: "non-vip negative balance rejected", isVIP: false, balance: -1, wantErr: true},
		{name: "vip positive balance passes", isVIP: true, balance: 150},
		{name: "vip former reserve amount still passes", isVIP: true, balance: 50},
		{name: "vip small positive balance passes", isVIP: true, balance: 0.01},
		{name: "vip zero balance rejected", isVIP: true, balance: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newVipEligibilityService(t, map[int64]float64{1: tt.balance}, nil)

			err := svc.checkBalanceEligibility(context.Background(), &User{ID: 1, IsVIP: tt.isVIP})
			if tt.wantErr {
				require.ErrorIs(t, err, ErrInsufficientBalance)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestCheckBalanceEligibilityTriggersVipUpgrade(t *testing.T) {
	calls := make(chan int64, 4)
	executor := vipUpgradeExecutorFunc(func(ctx context.Context, userID int64) bool {
		calls <- userID
		return true
	})
	svc := newVipEligibilityService(t, map[int64]float64{42: 150, 43: 50, 44: 100}, executor)

	require.NoError(t, svc.checkBalanceEligibility(context.Background(), &User{ID: 42}))
	select {
	case got := <-calls:
		require.Equal(t, int64(42), got)
	case <-time.After(time.Second):
		t.Fatal("expected a vip upgrade trigger")
	}

	require.NoError(t, svc.checkBalanceEligibility(context.Background(), &User{ID: 44}))
	select {
	case got := <-calls:
		require.Equal(t, int64(44), got)
	case <-time.After(time.Second):
		t.Fatal("expected a vip upgrade trigger at the threshold")
	}

	require.NoError(t, svc.checkBalanceEligibility(context.Background(), &User{ID: 43}))
	select {
	case got := <-calls:
		t.Fatalf("unexpected upgrade trigger for user %d", got)
	case <-time.After(50 * time.Millisecond):
	}
}

type vipUpgradeExecutorFunc func(ctx context.Context, userID int64) bool

func (f vipUpgradeExecutorFunc) EnsureUpgrade(ctx context.Context, userID int64) bool {
	return f(ctx, userID)
}


func (s *vipExecutorUserRepoStub) SetVIP(ctx context.Context, id int64, vip bool) (bool, error) {
	return false, nil
}
