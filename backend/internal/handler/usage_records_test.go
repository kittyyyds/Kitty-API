//go:build unit

package handler

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	ratelimit "github.com/Wei-Shaw/sub2api/internal/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

type recordsTestRepo struct {
	service.UsageLogRepository
	list func(int64, int64, time.Time, time.Time, *service.UsageRecordPosition, int) ([]service.UsageLog, error)
}

func (r recordsTestRepo) ListUsageRecords(_ context.Context, user, key int64, start, end time.Time, pos *service.UsageRecordPosition, limit int) ([]service.UsageLog, error) {
	return r.list(user, key, start, end, pos, limit)
}

func TestUsageRecordsJSONCSVCursorAndLimits(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = client.Close() })

	now := time.Now().UTC().Truncate(time.Second)
	rows := []service.UsageLog{
		{ID: 101, RequestID: "req-1", CreatedAt: now.Add(-2 * time.Minute), Model: "gpt-5.4", InputTokens: 100, OutputTokens: 20, TotalCost: 0.01, ActualCost: 0.01, RateMultiplier: 1},
		{ID: 102, RequestID: "req-2", CreatedAt: now.Add(-1 * time.Minute), Model: "claude-sonnet-4-5", InputTokens: 200, OutputTokens: 40, TotalCost: 0.02, ActualCost: 0.02, RateMultiplier: 1},
	}
	repo := recordsTestRepo{
		list: func(user, key int64, _, _ time.Time, after *service.UsageRecordPosition, limit int) ([]service.UsageLog, error) {
			require.Equal(t, int64(7), user)
			require.Equal(t, int64(99), key)
			var out []service.UsageLog
			for _, row := range rows {
				if after != nil && (row.CreatedAt.Before(after.CreatedAt) || (row.CreatedAt.Equal(after.CreatedAt) && row.ID <= after.ID)) {
					continue
				}
				out = append(out, row)
				if len(out) >= limit+1 {
					break
				}
			}
			return out, nil
		},
	}
	cfg := &config.Config{JWT: config.JWTConfig{Secret: "unit-test-cursor-secret"}}
	usageSvc := service.NewUsageService(repo, nil, nil, nil)
	usageH := NewUsageHandler(usageSvc, nil, nil, nil)
	h := NewUsageRecordsHandler(usageH, ratelimit.NewRateLimiter(client), cfg)

	router := gin.New()
	router.GET("/v1/usage/records", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: 99, UserID: 7, Name: "dev-key"})
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		h.List(c)
	})

	rangeQS := "start_time=" + now.Add(-1*time.Hour).Format(time.RFC3339) + "&end_time=" + now.Add(1*time.Minute).Format(time.RFC3339)
	// Page 1 JSON (limit=1 -> has_more=true)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/usage/records?"+rangeQS+"&limit=1", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var page1 struct {
		Data       []usageRecord `json:"data"`
		HasMore    bool          `json:"has_more"`
		NextCursor *string       `json:"next_cursor"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &page1))
	require.Len(t, page1.Data, 1)
	require.Equal(t, int64(101), page1.Data[0].ID)
	require.True(t, page1.HasMore)
	require.NotNil(t, page1.NextCursor)

	// Page 2 via cursor
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/v1/usage/records?"+rangeQS+"&limit=1&cursor="+*page1.NextCursor, nil)
	router.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)
	var page2 struct {
		Data    []usageRecord `json:"data"`
		HasMore bool          `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &page2))
	require.Len(t, page2.Data, 1)
	require.Equal(t, int64(102), page2.Data[0].ID)
	require.False(t, page2.HasMore)

	// CSV export
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodGet, "/v1/usage/records?"+rangeQS+"&format=csv", nil)
	router.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusOK, w3.Code)
	require.Contains(t, w3.Header().Get("Content-Type"), "text/csv")
	csvRows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(w3.Body.String(), "\ufeff"))).ReadAll()
	require.NoError(t, err)
	require.Len(t, csvRows, 3)

	// Reject window > 7 days
	w4 := httptest.NewRecorder()
	req4 := httptest.NewRequest(http.MethodGet, "/v1/usage/records?start_time="+now.Add(-10*24*time.Hour).Format(time.RFC3339)+"&end_time="+now.Format(time.RFC3339), nil)
	router.ServeHTTP(w4, req4)
	require.Equal(t, http.StatusBadRequest, w4.Code)
}
