package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type mediaUpstreamAdminStub struct {
	service.AdminService
	groups      []service.Group
	candidates  map[int64][]string
	lastUpdate  *service.UpdateGroupInput
	updateCount int
}

func (s *mediaUpstreamAdminStub) GetAllGroups(context.Context) ([]service.Group, error) {
	return s.groups, nil
}

func (s *mediaUpstreamAdminStub) GetGroup(_ context.Context, id int64) (*service.Group, error) {
	for i := range s.groups {
		if s.groups[i].ID == id {
			cp := s.groups[i]
			return &cp, nil
		}
	}
	return nil, service.ErrGroupNotFound
}

func (s *mediaUpstreamAdminStub) GetGroupModelsListCandidates(_ context.Context, id int64, _ string) ([]string, error) {
	return s.candidates[id], nil
}

func (s *mediaUpstreamAdminStub) UpdateGroup(_ context.Context, id int64, input *service.UpdateGroupInput) (*service.Group, error) {
	s.lastUpdate = input
	s.updateCount++
	for i := range s.groups {
		if s.groups[i].ID == id {
			if input.ImageModelPrices != nil {
				s.groups[i].ImageModelPrices = service.NormalizeImageModelPrices(input.ImageModelPrices)
			}
			if input.ImageRateIndependent != nil {
				s.groups[i].ImageRateIndependent = *input.ImageRateIndependent
			}
			if input.ImageRateMultiplier != nil {
				s.groups[i].ImageRateMultiplier = *input.ImageRateMultiplier
			}
			if input.ImageCountBilling != nil {
				s.groups[i].ImageCountBilling = *input.ImageCountBilling
			}
			cp := s.groups[i]
			return &cp, nil
		}
	}
	return nil, service.ErrGroupNotFound
}

func TestMediaUpstreamHandlerImageFlatPriceAndBilling(t *testing.T) {
	gin.SetMode(gin.TestMode)
	p1k := 1.0
	stub := &mediaUpstreamAdminStub{
		groups: []service.Group{
			{
				ID:                   3,
				Name:                 "OpenAI · 生图",
				Description:          "高速出图主力分组",
				Platform:             service.PlatformOpenAI,
				AllowImageGeneration: true,
				RateMultiplier:       0.8,
				ImagePrice1K:         &p1k,
			},
			{
				ID:                   24,
				Name:                 "Grok · 已关闭生图",
				Platform:             service.PlatformGrok,
				AllowImageGeneration: false,
				ImageModelPrices: map[string]map[string]float64{
					"grok-imagine-image": {"1k": 0.02},
				},
			},
		},
		candidates: map[int64][]string{
			3:  {"gpt-image-2", "gpt-image-2.5-sunburst", "gpt-5.4"},
			24: {"grok-imagine-image"},
		},
	}

	h := NewMediaUpstreamHandler(stub, nil)
	r := gin.New()
	r.GET("/api/v1/admin/image-upstream", h.GetImageUpstream)
	r.PUT("/api/v1/admin/image-upstream/model-price", h.SetImageModelPrice)
	r.GET("/api/v1/admin/video-upstream", h.GetVideoUpstream)

	// 1. GET image-upstream lists image models only (filters out gpt-5.4) and includes group description + allow_image_generation
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/image-upstream", nil))
	require.Equal(t, http.StatusOK, w.Code)
	var getResp struct {
		Data ImageAdminState `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &getResp))
	require.Len(t, getResp.Data.Groups, 1)
	require.Equal(t, "高速出图主力分组", getResp.Data.Groups[0].Description)
	require.True(t, getResp.Data.Groups[0].AllowImageGeneration)
	require.Len(t, getResp.Data.Groups[0].Pricing, 2)

	// 2. PUT model-price sets flat price across 1k/2k/4k and locks independent 1x multiplier
	body := `{"group_id":3,"model":"gpt-image-2.5-sunburst","price":0.052,"flat_independent":true}`
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/model-price", bytes.NewBufferString(body))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)
	require.NotNil(t, stub.lastUpdate)
	require.Equal(t, 0.052, stub.groups[0].ImageModelPrices["gpt-image-2.5-sunburst"]["2k"])
	require.True(t, stub.groups[0].ImageRateIndependent)
	require.Equal(t, 1.0, stub.groups[0].ImageRateMultiplier)
	require.True(t, stub.groups[0].ImageCountBilling)

	// 3. BillingService.CalculateImageCost prioritizes ImagePriceConfig.ModelPrices over flat group ImagePrice1K
	bs := &service.BillingService{}
	cost := bs.CalculateImageCost("gpt-image-2.5-sunburst", "2K", 1, &service.ImagePriceConfig{
		Price1K:     &p1k,
		ModelPrices: stub.groups[0].ImageModelPrices,
	}, 1.0)
	require.InDelta(t, 0.052, cost.ActualCost, 1e-9)

	// 4. GET video-upstream succeeds cleanly
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, httptest.NewRequest(http.MethodGet, "/api/v1/admin/video-upstream", nil))
	require.Equal(t, http.StatusOK, w3.Code)
}

func TestMediaUpstreamHandlerPerTierAndBatchPrices(t *testing.T) {
	gin.SetMode(gin.TestMode)
	p1k := 0.10
	p2k := 0.20
	p4k := 0.40
	stub := &mediaUpstreamAdminStub{
		groups: []service.Group{{
			ID:                   7,
			Name:                 "Kityy线路①",
			Description:          "多分辨率生图测试",
			Platform:             service.PlatformOpenAI,
			AllowImageGeneration: true,
			RateMultiplier:       1.5,
			ImagePrice1K:         &p1k,
			ImagePrice2K:         &p2k,
			ImagePrice4K:         &p4k,
		}},
		candidates: map[int64][]string{
			7: {"gpt-image-1", "gpt-image-2", "nano-banana-pro"},
		},
	}

	h := NewMediaUpstreamHandler(stub, nil)
	r := gin.New()
	r.GET("/api/v1/admin/image-upstream", h.GetImageUpstream)
	r.PUT("/api/v1/admin/image-upstream/model-price", h.SetImageModelPrice)
	r.PUT("/api/v1/admin/image-upstream/group-prices", h.SaveImageGroupPrices)

	bs := &service.BillingService{}

	// 1. Distinct 1K / 2K / 4K prices on a single model
	body1 := `{"group_id":7,"model":"gpt-image-1","tiers":{"1k":0.02,"2k":0.04,"4k":0.08},"flat_independent":true}`
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/model-price", bytes.NewBufferString(body1))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)
	require.Equal(t, http.StatusOK, w1.Code)
	require.Equal(t, 0.02, stub.groups[0].ImageModelPrices["gpt-image-1"]["1k"])
	require.Equal(t, 0.04, stub.groups[0].ImageModelPrices["gpt-image-1"]["2k"])
	require.Equal(t, 0.08, stub.groups[0].ImageModelPrices["gpt-image-1"]["4k"])
	require.True(t, stub.groups[0].ImageRateIndependent)
	require.Equal(t, 1.0, stub.groups[0].ImageRateMultiplier)
	require.True(t, stub.groups[0].ImageCountBilling)

	cfg := &service.ImagePriceConfig{
		Price1K:     &p1k,
		Price2K:     &p2k,
		Price4K:     &p4k,
		ModelPrices: stub.groups[0].ImageModelPrices,
	}
	require.InDelta(t, 0.02, bs.CalculateImageCost("gpt-image-1", "1K", 1, cfg, 1.0).ActualCost, 1e-9)
	require.InDelta(t, 0.04, bs.CalculateImageCost("gpt-image-1", "2K", 1, cfg, 1.0).ActualCost, 1e-9)
	require.InDelta(t, 0.08, bs.CalculateImageCost("gpt-image-1", "4K", 1, cfg, 1.0).ActualCost, 1e-9)

	// 2. Partial tier override: only 4K overridden, 1K and 2K fall back to group defaults
	body2 := `{"group_id":7,"model":"gpt-image-2","tiers":{"4k":0.15}}`
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/model-price", bytes.NewBufferString(body2))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)
	require.Equal(t, map[string]float64{"4k": 0.15}, stub.groups[0].ImageModelPrices["gpt-image-2"])

	cfg.ModelPrices = stub.groups[0].ImageModelPrices
	require.InDelta(t, 0.10, bs.CalculateImageCost("gpt-image-2", "1K", 1, cfg, 1.0).ActualCost, 1e-9)
	require.InDelta(t, 0.20, bs.CalculateImageCost("gpt-image-2", "2K", 1, cfg, 1.0).ActualCost, 1e-9)
	require.InDelta(t, 0.15, bs.CalculateImageCost("gpt-image-2", "4K", 1, cfg, 1.0).ActualCost, 1e-9)

	// 3. Clear override via clear:true removes model override and restores group default
	body3 := `{"group_id":7,"model":"gpt-image-2","clear":true}`
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/model-price", bytes.NewBufferString(body3))
	req3.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusOK, w3.Code)
	_, stillExists := stub.groups[0].ImageModelPrices["gpt-image-2"]
	require.False(t, stillExists)
	cfg.ModelPrices = stub.groups[0].ImageModelPrices
	require.InDelta(t, 0.40, bs.CalculateImageCost("gpt-image-2", "4K", 1, cfg, 1.0).ActualCost, 1e-9)

	// 4. Clear via empty tiers map also removes manual override
	body4 := `{"group_id":7,"model":"gpt-image-1","tiers":{}}`
	w4 := httptest.NewRecorder()
	req4 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/model-price", bytes.NewBufferString(body4))
	req4.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w4, req4)
	require.Equal(t, http.StatusOK, w4.Code)
	require.Empty(t, stub.groups[0].ImageModelPrices)

	// 5. Batch group save atomically updates multiple models in a single UpdateGroup call
	stub.updateCount = 0
	batchBody := `{
		"group_id": 7,
		"flat_independent": true,
		"models": [
			{"model": "gpt-image-1", "tiers": {"1k": 0.03, "2k": 0.06, "4k": 0.12}},
			{"model": "nano-banana-pro", "tiers": {"1k": 0.05, "2k": 0.09, "4k": 0.18}}
		]
	}`
	w5 := httptest.NewRecorder()
	req5 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/group-prices", bytes.NewBufferString(batchBody))
	req5.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w5, req5)
	require.Equal(t, http.StatusOK, w5.Code)
	require.Equal(t, 1, stub.updateCount)
	require.Equal(t, map[string]float64{"1k": 0.03, "2k": 0.06, "4k": 0.12}, stub.groups[0].ImageModelPrices["gpt-image-1"])
	require.Equal(t, map[string]float64{"1k": 0.05, "2k": 0.09, "4k": 0.18}, stub.groups[0].ImageModelPrices["nano-banana-pro"])

	// 6. Batch validation failure is atomic (negative price rejects without calling UpdateGroup)
	stub.updateCount = 0
	badBatch := `{
		"group_id": 7,
		"models": [
			{"model": "gpt-image-1", "tiers": {"1k": 0.99}},
			{"model": "nano-banana-pro", "tiers": {"2k": -0.5}}
		]
	}`
	w6 := httptest.NewRecorder()
	req6 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/group-prices", bytes.NewBufferString(badBatch))
	req6.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w6, req6)
	require.Equal(t, http.StatusBadRequest, w6.Code)
	require.Equal(t, 0, stub.updateCount)
	require.Equal(t, 0.03, stub.groups[0].ImageModelPrices["gpt-image-1"]["1k"])

	// 7. Batch clear removes one model while preserving others
	clearBatch := `{
		"group_id": 7,
		"models": [
			{"model": "gpt-image-1", "clear": true}
		]
	}`
	w7 := httptest.NewRecorder()
	req7 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/group-prices", bytes.NewBufferString(clearBatch))
	req7.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w7, req7)
	require.Equal(t, http.StatusOK, w7.Code)
	_, hasModel1 := stub.groups[0].ImageModelPrices["gpt-image-1"]
	require.False(t, hasModel1)
	require.Equal(t, 0.05, stub.groups[0].ImageModelPrices["nano-banana-pro"]["1k"])
}

func TestMediaUpstreamHandlerAdversarialValidationAndCanonicalization(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. Direct NaN / +Inf / -Inf / negative / invalid tier key rejection
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)
	neg := -0.01

	for _, tc := range []struct {
		name  string
		price *float64
		tiers map[string]float64
	}{
		{name: "nan price", price: &nan},
		{name: "posInf price", price: &posInf},
		{name: "negInf price", price: &negInf},
		{name: "negative price", price: &neg},
		{name: "nan tier", tiers: map[string]float64{"1k": nan}},
		{name: "posInf tier", tiers: map[string]float64{"2k": posInf}},
		{name: "negInf tier", tiers: map[string]float64{"4k": negInf}},
		{name: "negative tier", tiers: map[string]float64{"1k": -0.01}},
		{name: "unsupported tier key", tiers: map[string]float64{"3k": 0.05}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			updated := map[string]map[string]float64{}
			manual := map[string]bool{}
			_, err := applyImageModelPriceMutation(updated, manual, 7, "gpt-image-1", tc.price, tc.tiers, false)
			require.Error(t, err)
			require.Empty(t, updated)
			require.Empty(t, manual)
		})
	}

	// 2. HTTP unsupported tier key rejected with 400 and does not call UpdateGroup
	stub := &mediaUpstreamAdminStub{
		groups: []service.Group{{
			ID:                   9,
			Name:                 "Canonical Group",
			Platform:             service.PlatformOpenAI,
			AllowImageGeneration: true,
			ImageModelPrices: map[string]map[string]float64{
				"openai/gpt-image-1": {"1K": 0.02, "2K": 0.04, "4K": 0.08},
			},
		}},
		candidates: map[int64][]string{
			9: {"openai/gpt-image-1", "gpt-image-1"},
		},
	}
	h := NewMediaUpstreamHandler(stub, nil)
	r := gin.New()
	r.GET("/api/v1/admin/image-upstream", h.GetImageUpstream)
	r.PUT("/api/v1/admin/image-upstream/model-price", h.SetImageModelPrice)

	// GET deduplicates prefixed + canonical model into a single entry and lowercases manual_prices tiers
	wGet := httptest.NewRecorder()
	r.ServeHTTP(wGet, httptest.NewRequest(http.MethodGet, "/api/v1/admin/image-upstream", nil))
	require.Equal(t, http.StatusOK, wGet.Code)
	var stateResp struct {
		Data ImageAdminState `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wGet.Body.Bytes(), &stateResp))
	require.Len(t, stateResp.Data.Groups, 1)
	require.Len(t, stateResp.Data.Groups[0].Pricing, 1)
	require.Equal(t, 0.02, stateResp.Data.Groups[0].ManualPrices["gpt-image-1"]["1k"])

	// Unsupported tier rejected via HTTP
	wBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/model-price", bytes.NewBufferString(`{"group_id":9,"model":"gpt-image-1","tiers":{"3k":0.05}}`))
	reqBad.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBad, reqBad)
	require.Equal(t, http.StatusBadRequest, wBad.Code)
	require.Equal(t, 0, stub.updateCount)

	// Clearing via canonical name removes legacy prefixed key cleanly
	wClear := httptest.NewRecorder()
	reqClear := httptest.NewRequest(http.MethodPut, "/api/v1/admin/image-upstream/model-price", bytes.NewBufferString(`{"group_id":9,"model":"gpt-image-1","clear":true}`))
	reqClear.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wClear, reqClear)
	require.Equal(t, http.StatusOK, wClear.Code)
	require.Empty(t, stub.groups[0].ImageModelPrices)
}
