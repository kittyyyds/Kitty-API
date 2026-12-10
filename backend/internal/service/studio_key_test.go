package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsStudioInternalAPIKeyValue(t *testing.T) {
	require.True(t, IsStudioInternalAPIKeyValue("sk-kstudio-0123456789abcdef"))
	require.True(t, IsStudioInternalAPIKeyValue("$sha256$"+KittyAPIKeyDigest("sk-kstudio-abc")+"$sk-kst...cdef"))
	require.False(t, IsStudioInternalAPIKeyValue("sk-0123456789abcdef0123456789abcdef"))
	require.False(t, IsStudioInternalAPIKeyValue(""))
}

func TestValidateCustomKeyRejectsStudioPrefix(t *testing.T) {
	svc := &APIKeyService{}
	require.ErrorIs(t, svc.ValidateCustomKey("sk-kstudio-1234567890abcdef"), ErrAPIKeyInvalidChars)
	require.ErrorIs(t, svc.ValidateCustomKey("SK-KST-1234567890abcdef"), ErrAPIKeyInvalidChars)
	require.NoError(t, svc.ValidateCustomKey("sk-custom-1234567890abcdef"))
}

func TestStudioInternalKeyNameTruncation(t *testing.T) {
	require.Equal(t, "AI 创作台 · 默认线路", studioInternalKeyName("  "))
	require.Equal(t, "AI 创作台 · Grok媒体", studioInternalKeyName("Grok媒体"))
	long := ""
	for i := 0; i < 120; i++ {
		long += "测"
	}
	require.Equal(t, 100, len([]rune(studioInternalKeyName(long))))
}

func TestEnsureStudioGroupKeyValidation(t *testing.T) {
	svc := &APIKeyService{}
	_, err := svc.EnsureStudioGroupKey(context.Background(), 0, 1)
	require.Error(t, err)
}

func TestStudioOnlyGroupVisibilityIsolation(t *testing.T) {
	svc := &APIKeyService{}
	user := &User{ID: 7, Status: StatusActive, AllowedGroups: []int64{20}}
	publicStudioGroup := &Group{ID: 10, SubscriptionType: SubscriptionTypeStandard, IsExclusive: false, StudioOnly: true}
	exclusiveStudioGroup := &Group{ID: 20, SubscriptionType: SubscriptionTypeStandard, IsExclusive: true, StudioOnly: true}
	deniedExclusiveStudioGroup := &Group{ID: 30, SubscriptionType: SubscriptionTypeStandard, IsExclusive: true, StudioOnly: true}
	normalPublicGroup := &Group{ID: 40, SubscriptionType: SubscriptionTypeStandard, IsExclusive: false, StudioOnly: false}

	// Studio-only groups are hidden from normal API key creation/binding.
	require.False(t, svc.canUserBindGroupInternal(user, publicStudioGroup, nil))
	require.False(t, svc.canUserBindGroupInternal(user, exclusiveStudioGroup, nil))
	require.False(t, svc.canUserBindGroup(context.Background(), user, publicStudioGroup))
	require.True(t, svc.canUserBindGroupInternal(user, normalPublicGroup, nil))

	// Studio-only public groups remain visible and usable in Studio for all logged-in users.
	require.True(t, svc.canUserUseStudioGroupInternal(user, publicStudioGroup, nil))
	require.True(t, svc.canUserUseStudioGroup(context.Background(), user, publicStudioGroup))
	require.True(t, svc.canUserUseStudioGroupInternal(user, exclusiveStudioGroup, nil))
	require.False(t, svc.canUserUseStudioGroupInternal(user, deniedExclusiveStudioGroup, nil))
	require.True(t, svc.canUserUseStudioGroupInternal(user, normalPublicGroup, nil))
}
