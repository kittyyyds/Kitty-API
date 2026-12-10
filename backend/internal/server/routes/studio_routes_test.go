package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRewriteStudioCanonicalPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	var seen string
	g := r.Group("/api/v1/studio/groups/:group_id")
	g.Use(rewriteStudioCanonicalPath())
	g.POST("/images/generations", func(c *gin.Context) {
		seen = c.Request.URL.Path
		c.Status(http.StatusOK)
	})
	g.GET("/images/tasks/:task_id", func(c *gin.Context) {
		seen = c.Request.URL.Path
		c.Status(http.StatusOK)
	})
	g.POST("/videos/edits", func(c *gin.Context) {
		seen = c.Request.URL.Path
		c.Status(http.StatusOK)
	})
	g.POST("/contents/generations/tasks", func(c *gin.Context) {
		seen = c.Request.URL.Path
		c.Status(http.StatusOK)
	})
	g.POST("/v1beta/models/*modelAction", func(c *gin.Context) {
		seen = c.Request.URL.Path
		c.Status(http.StatusOK)
	})

	cases := []struct {
		method string
		req    string
		want   string
	}{
		{http.MethodPost, "/api/v1/studio/groups/42/images/generations", "/v1/images/generations"},
		{http.MethodGet, "/api/v1/studio/groups/42/images/tasks/task_123", "/v1/images/tasks/task_123"},
		{http.MethodPost, "/api/v1/studio/groups/42/videos/edits", "/v1/videos/edits"},
		{http.MethodPost, "/api/v1/studio/groups/42/contents/generations/tasks", "/v1/contents/generations/tasks"},
		{http.MethodPost, "/api/v1/studio/groups/42/v1beta/models/gemini-2.5-flash-image:generateContent", "/v1beta/models/gemini-2.5-flash-image:generateContent"},
	}

	for _, tc := range cases {
		seen = ""
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.req, nil))
		require.Equal(t, http.StatusOK, w.Code, tc.req)
		require.Equal(t, tc.want, seen, tc.req)
		require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
	}
}
