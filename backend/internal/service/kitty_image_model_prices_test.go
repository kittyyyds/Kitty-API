package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImageModelPricesAuthSnapshotRoundtripAndBilling(t *testing.T) {
	groupID := int64(77)
	p1k := 0.10
	p2k := 0.20
	p4k := 0.40
	apiKey := &APIKey{
		ID:      101,
		UserID:  55,
		GroupID: &groupID,
		Key:     "sk-image-tier-roundtrip",
		Name:    "image-tier-roundtrip",
		Status:  StatusActive,
		User: &User{
			ID:          55,
			Email:       "img@test.local",
			Status:      StatusActive,
			Concurrency: 5,
		},
		Group: &Group{
			ID:                   groupID,
			Name:                 "Kityy线路①",
			Platform:             PlatformOpenAI,
			Status:               StatusActive,
			Hydrated:             true,
			AllowImageGeneration: true,
			ImageCountBilling:    true,
			ImageRateIndependent: true,
			ImageRateMultiplier:  1.0,
			ImagePrice1K:         &p1k,
			ImagePrice2K:         &p2k,
			ImagePrice4K:         &p4k,
			ImageModelPrices: map[string]map[string]float64{
				"gpt-image-1": {"1k": 0.02, "2k": 0.04, "4k": 0.08},
				"gpt-image-2": {"4k": 0.15},
			},
		},
	}

	svc := &APIKeyService{}
	snapshot := svc.snapshotFromAPIKey(context.Background(), apiKey)
	require.NotNil(t, snapshot)
	require.Equal(t, apiKeyAuthSnapshotVersion, snapshot.Version)

	raw, err := json.Marshal(&APIKeyAuthCacheEntry{Snapshot: snapshot})
	require.NoError(t, err)
	var restored APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(raw, &restored))

	materialized, used, err := svc.applyAuthCacheEntry(apiKey.Key, &restored)
	require.NoError(t, err)
	require.True(t, used)
	require.NotNil(t, materialized.Group)
	require.Equal(t, map[string]float64{"1k": 0.02, "2k": 0.04, "4k": 0.08}, materialized.Group.ImageModelPrices["gpt-image-1"])
	require.Equal(t, map[string]float64{"4k": 0.15}, materialized.Group.ImageModelPrices["gpt-image-2"])

	bs := &BillingService{}
	cfg := imagePriceConfigFromAPIKey(materialized)
	require.InDelta(t, 0.02, bs.CalculateImageCost("gpt-image-1", "1K", 1, cfg, 1.0).ActualCost, 1e-9)
	require.InDelta(t, 0.04, bs.CalculateImageCost("gpt-image-1", "2K", 1, cfg, 1.0).ActualCost, 1e-9)
	require.InDelta(t, 0.08, bs.CalculateImageCost("gpt-image-1", "4K", 1, cfg, 1.0).ActualCost, 1e-9)
	// Partial override falls back to flat group defaults for 1K/2K
	require.InDelta(t, 0.10, bs.CalculateImageCost("gpt-image-2", "1K", 1, cfg, 1.0).ActualCost, 1e-9)
	require.InDelta(t, 0.20, bs.CalculateImageCost("gpt-image-2", "2K", 1, cfg, 1.0).ActualCost, 1e-9)
	require.InDelta(t, 0.15, bs.CalculateImageCost("gpt-image-2", "4K", 1, cfg, 1.0).ActualCost, 1e-9)

	// Plaza display pricing reflects per-model overrides
	plaza := plazaImageDisplayPricing(&ChannelModelPricing{BillingMode: BillingModeImage}, materialized.Group, "gpt-image-1")
	require.Len(t, plaza.Intervals, 3)
	require.InDelta(t, 0.02, *plaza.Intervals[0].PerRequestPrice, 1e-9)
	require.InDelta(t, 0.04, *plaza.Intervals[1].PerRequestPrice, 1e-9)
	require.InDelta(t, 0.08, *plaza.Intervals[2].PerRequestPrice, 1e-9)

	// Duplicate group deep-clones ImageModelPrices
	dup := cloneGroupForDuplicate(materialized.Group, "op-1")
	require.Equal(t, materialized.Group.ImageModelPrices, dup.ImageModelPrices)
	dup.ImageModelPrices["gpt-image-1"]["1k"] = 999
	require.Equal(t, 0.02, materialized.Group.ImageModelPrices["gpt-image-1"]["1k"])
}
