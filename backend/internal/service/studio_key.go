package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

const (
	StudioInternalKeyPrefix     = "sk-kstudio-"
	StudioInternalKeyMaskMarker = "$sk-kst"
	studioInternalKeyNamePrefix = "AI 创作台 · "
)

func IsStudioInternalAPIKeyValue(rawOrStored string) bool {
	if rawOrStored == "" {
		return false
	}
	return strings.HasPrefix(rawOrStored, StudioInternalKeyPrefix) ||
		strings.Contains(rawOrStored, StudioInternalKeyMaskMarker)
}

func IsStudioInternalAPIKey(key *APIKey) bool {
	return key != nil && IsStudioInternalAPIKeyValue(key.Key)
}

func studioInternalKeyName(groupName string) string {
	trimmed := strings.TrimSpace(groupName)
	if trimmed == "" {
		trimmed = "默认线路"
	}
	full := studioInternalKeyNamePrefix + trimmed
	runes := []rune(full)
	if len(runes) > 100 {
		return string(runes[:100])
	}
	return full
}

type studioAPIKeyRepo interface {
	FindStudioKeyByUserAndGroup(ctx context.Context, userID, groupID int64) (*APIKey, error)
}

func (s *APIKeyService) GetUserByIDForStudio(ctx context.Context, userID int64) (*User, error) {
	if s == nil || s.userRepo == nil || userID <= 0 {
		return nil, ErrUserNotFound
	}
	return s.userRepo.GetByID(ctx, userID)
}

func (s *APIKeyService) canUserUseStudioGroupInternal(user *User, group *Group, subscribedGroupIDs map[int64]bool) bool {
	if user == nil || group == nil {
		return false
	}
	if group.StudioOnly {
		if group.IsSubscriptionType() {
			return subscribedGroupIDs[group.ID]
		}
		if group.IsExclusive {
			return user.CanBindGroup(group.ID, true)
		}
		return true
	}
	return s.canUserBindGroupInternal(user, group, subscribedGroupIDs)
}

func (s *APIKeyService) canUserUseStudioGroup(ctx context.Context, user *User, group *Group) bool {
	if user == nil || group == nil {
		return false
	}
	if group.StudioOnly {
		if group.IsSubscriptionType() {
			_, err := s.userSubRepo.GetActiveByUserIDAndGroupID(ctx, user.ID, group.ID)
			return err == nil
		}
		if group.IsExclusive {
			return user.CanBindGroup(group.ID, true)
		}
		return true
	}
	return s.canUserBindGroup(ctx, user, group)
}

// GetStudioGroups returns active groups usable in the media Studio, including studio-only
// groups that are hidden from normal API key creation.
func (s *APIKeyService) GetStudioGroups(ctx context.Context, userID int64) ([]Group, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	allGroups, err := s.groupRepo.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active groups: %w", err)
	}
	activeSubscriptions, err := s.userSubRepo.ListActiveByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list active subscriptions: %w", err)
	}
	subscribedGroupIDs := make(map[int64]bool, len(activeSubscriptions))
	for _, sub := range activeSubscriptions {
		subscribedGroupIDs[sub.GroupID] = true
	}
	studioGroups := make([]Group, 0, len(allGroups))
	for _, group := range allGroups {
		if s.canUserUseStudioGroupInternal(user, &group, subscribedGroupIDs) {
			studioGroups = append(studioGroups, group)
		}
	}
	return studioGroups, nil
}

// EnsureStudioGroupKey returns or lazily creates a hidden system-managed API key
// bound to (userID, groupID) so JWT-authenticated Studio requests reuse the full
// gateway auth, billing, concurrency, and usage logging pipeline without exposing raw keys.
func (s *APIKeyService) EnsureStudioGroupKey(ctx context.Context, userID, groupID int64) (*APIKey, error) {
	if s == nil || s.userRepo == nil || s.groupRepo == nil || s.apiKeyRepo == nil {
		return nil, fmt.Errorf("api key service is not fully configured")
	}
	if userID <= 0 || groupID <= 0 {
		return nil, ErrGroupNotAllowed
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive() {
		return nil, ErrUserNotActive
	}

	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if !group.IsActive() {
		return nil, ErrGroupNotAllowed
	}
	if !s.canUserUseStudioGroup(ctx, user, group) {
		return nil, ErrGroupNotAllowed
	}

	sfKey := fmt.Sprintf("studio-key:%d:%d", userID, groupID)
	val, err, _ := s.authGroup.Do(sfKey, func() (any, error) {
		if finder, ok := s.apiKeyRepo.(studioAPIKeyRepo); ok {
			existing, findErr := finder.FindStudioKeyByUserAndGroup(ctx, userID, groupID)
			if findErr == nil && existing != nil {
				s.compileAPIKeyIPRules(existing)
				return existing, nil
			}
			if findErr != nil && !errors.Is(findErr, ErrAPIKeyNotFound) {
				return nil, findErr
			}
		}

		rawBytes := make([]byte, 32)
		if _, randErr := rand.Read(rawBytes); randErr != nil {
			return nil, fmt.Errorf("generate studio key bytes: %w", randErr)
		}
		gid := group.ID
		apiKey := &APIKey{
			UserID:   userID,
			Key:      StudioInternalKeyPrefix + hex.EncodeToString(rawBytes),
			Name:     studioInternalKeyName(group.Name),
			GroupID:  &gid,
			GroupIDs: []int64{gid},
			Group:    group,
			User:     user,
			Status:   StatusActive,
		}
		if createErr := s.apiKeyRepo.Create(ctx, apiKey); createErr != nil {
			return nil, fmt.Errorf("create studio api key: %w", createErr)
		}
		if repo, ok := s.apiKeyRepo.(kittyAPIKeySecretRepo); ok && apiKey.ID > 0 {
			loaded, loadErr := repo.KittyGetByIDForAuth(ctx, apiKey.ID)
			if loadErr == nil && loaded != nil {
				s.compileAPIKeyIPRules(loaded)
				return loaded, nil
			}
		}
		s.compileAPIKeyIPRules(apiKey)
		return apiKey, nil
	})
	if err != nil {
		return nil, err
	}
	apiKey, ok := val.(*APIKey)
	if !ok || apiKey == nil {
		return nil, fmt.Errorf("failed to resolve studio api key")
	}
	return apiKey, nil
}
