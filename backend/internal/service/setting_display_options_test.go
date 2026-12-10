//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type displaySettingsRepoStub struct {
	data    map[string]string
	updates map[string]string
}

func (r *displaySettingsRepoStub) Get(_ context.Context, key string) (*Setting, error) {
	v, ok := r.data[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: v}, nil
}
func (r *displaySettingsRepoStub) GetValue(_ context.Context, key string) (string, error) {
	v, ok := r.data[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}
func (r *displaySettingsRepoStub) Set(_ context.Context, key, value string) error {
	if r.data == nil {
		r.data = map[string]string{}
	}
	r.data[key] = value
	return nil
}
func (r *displaySettingsRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.data[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}
func (r *displaySettingsRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	r.updates = settings
	if r.data == nil {
		r.data = map[string]string{}
	}
	for k, v := range settings {
		r.data[k] = v
	}
	return nil
}
func (r *displaySettingsRepoStub) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(r.data))
	for k, v := range r.data {
		out[k] = v
	}
	return out, nil
}
func (r *displaySettingsRepoStub) Delete(_ context.Context, key string) error {
	delete(r.data, key)
	return nil
}

func TestDisplaySettings_RoundTripAndPublicInjection(t *testing.T) {
	repo := &displaySettingsRepoStub{data: map[string]string{}}
	svc := NewSettingService(repo, &config.Config{})

	// Defaults when keys are absent from DB
	pubDefaults, err := svc.GetPublicSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "", pubDefaults.APIBaseURLDescription)
	require.True(t, pubDefaults.UsageShowLongContextBadge)
	require.True(t, pubDefaults.UsageShowCacheRate)
	require.False(t, pubDefaults.UsageShowCacheRateToUsers)
	require.False(t, pubDefaults.UsageShowUpstreamResponseModelToUsers)

	// Persist custom values via buildSystemSettingsUpdates
	updates, err := svc.buildSystemSettingsUpdates(context.Background(), &SystemSettings{
		APIBaseURLDescription:                 "  直连线路  ",
		UsageShowLongContextBadge:             false,
		UsageShowCacheRate:                    true,
		UsageShowCacheRateToUsers:             true,
		UsageShowUpstreamResponseModelToUsers: true,
	})
	require.NoError(t, err)
	require.NoError(t, repo.SetMultiple(context.Background(), updates))

	all, err := svc.GetAllSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "直连线路", all.APIBaseURLDescription)
	require.False(t, all.UsageShowLongContextBadge)
	require.True(t, all.UsageShowCacheRate)
	require.True(t, all.UsageShowCacheRateToUsers)
	require.True(t, all.UsageShowUpstreamResponseModelToUsers)

	rawInj, err := svc.GetPublicSettingsForInjection(context.Background())
	require.NoError(t, err)
	inj, ok := rawInj.(*PublicSettingsInjectionPayload)
	require.True(t, ok)
	require.Equal(t, "直连线路", inj.APIBaseURLDescription)
	require.False(t, inj.UsageShowLongContextBadge)
	require.True(t, inj.UsageShowCacheRate)
	require.True(t, inj.UsageShowCacheRateToUsers)
	require.True(t, inj.UsageShowUpstreamResponseModelToUsers)

	showCacheUsers, showUpstreamModelUsers := svc.UserUsageDisplayVisibility(context.Background())
	require.True(t, showCacheUsers)
	require.True(t, showUpstreamModelUsers)

	// Disabling usage_show_cache_rate coerces usage_show_cache_rate_to_users to false
	updatesOff, err := svc.buildSystemSettingsUpdates(context.Background(), &SystemSettings{
		UsageShowCacheRate:        false,
		UsageShowCacheRateToUsers: true,
	})
	require.NoError(t, err)
	require.Equal(t, "false", updatesOff[SettingKeyUsageShowCacheRate])
	require.Equal(t, "false", updatesOff[SettingKeyUsageShowCacheRateToUsers])

	require.NoError(t, repo.SetMultiple(context.Background(), map[string]string{
		SettingKeyUsageShowCacheRate:                  "false",
		SettingKeyUsageShowCacheRateToUsers:           "true",
		SettingKeyUsageShowUpstreamResponseModelToUsers: "false",
	}))
	showCacheUsers, showUpstreamModelUsers = svc.UserUsageDisplayVisibility(context.Background())
	require.False(t, showCacheUsers)
	require.False(t, showUpstreamModelUsers)
}
