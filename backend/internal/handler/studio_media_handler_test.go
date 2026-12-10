package handler

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

var testHandlerPNG = []byte{
	0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
	0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
	0xDE, 0x00, 0x00, 0x00, 0x0C, 0x49, 0x44, 0x41,
	0x54, 0x08, 0xD7, 0x63, 0xF8, 0xCF, 0xC0, 0x00,
	0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xDD, 0x8D,
	0xB0, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E,
	0x44, 0xAE, 0x42, 0x60, 0x82,
}

func setupStudioMediaHandlerTest(t *testing.T, authUserID int64) (*gin.Engine, *service.StudioMediaRetentionService, sqlmock.Sqlmock, func()) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	cfg := &config.Config{
		Pricing: config.PricingConfig{DataDir: t.TempDir()},
		JWT:     config.JWTConfig{Secret: "handler-test-jwt-secret-studio-media-123456"},
	}
	svc := service.NewStudioMediaRetentionService(db, cfg, nil, nil)
	h := NewStudioMediaHandler(svc)

	r := gin.New()
	v1 := r.Group("/api/v1")

	authMW := func(c *gin.Context) {
		if authUserID > 0 {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: authUserID})
		}
		c.Next()
	}

	// Register exact route layout used in RegisterKittyRoutes to verify zero Gin route conflicts.
	authed := v1.Group("/studio/media")
	authed.Use(authMW)
	authed.GET("", h.List)
	authed.POST("/archive", h.Archive)
	authed.POST("/:id/extend", h.Extend)
	authed.DELETE("/:id", h.Delete)

	contentGroup := v1.Group("/studio/media")
	contentGroup.Use(func(c *gin.Context) {
		if c.GetHeader("X-Test-Auth-User") == "owner" && authUserID > 0 {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: authUserID})
		}
		c.Next()
	})
	contentGroup.GET("/:id/content", h.Content)
	contentGroup.HEAD("/:id/content", h.Content)

	return r, svc, mock, func() { _ = db.Close() }
}

func expectHandlerSchema(mock sqlmock.Sqlmock) {
	mock.ExpectExec(`CREATE TABLE IF NOT EXISTS studio_media_assets`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`CREATE INDEX IF NOT EXISTS idx_studio_media_assets_user_kind_created`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`CREATE INDEX IF NOT EXISTS idx_studio_media_assets_expires_at`).WillReturnResult(sqlmock.NewResult(0, 0))
}

func TestStudioMediaHandlerArchiveMultipartAndJSON(t *testing.T) {
	r, svc, mock, cleanup := setupStudioMediaHandlerTest(t, 42)
	defer cleanup()

	// 1. Multipart upload
	expectHandlerSchema(mock)
	mock.ExpectExec(`INSERT INTO studio_media_assets`).WillReturnResult(sqlmock.NewResult(1, 1))

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("kind", "image"))
	require.NoError(t, writer.WriteField("job_id", "job-mp"))
	require.NoError(t, writer.WriteField("model", "gpt-image-1"))
	require.NoError(t, writer.WriteField("prompt", "sunset over ocean"))
	require.NoError(t, writer.WriteField("group_id", "11"))
	require.NoError(t, writer.WriteField("group_name", "Kitty Line 1"))
	require.NoError(t, writer.WriteField("params", `{"resolution":"2k"}`))

	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", `form-data; name="file"; filename="out.png"`)
	partHeader.Set("Content-Type", "image/png")
	part, err := writer.CreatePart(partHeader)
	require.NoError(t, err)
	_, err = part.Write(testHandlerPNG)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/studio/media/archive", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Code int                      `json:"code"`
		Data service.StudioMediaAsset `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 0, resp.Code)
	require.Equal(t, "image", resp.Data.Kind)
	require.Equal(t, "image/png", resp.Data.MimeType)
	require.Equal(t, int64(11), resp.Data.GroupID)
	require.Equal(t, "2k", resp.Data.Params["resolution"])
	require.FileExists(t, filepath.Join(svc.StorageDir(), resp.Data.ID+".png"))

	// 2. JSON data_url upload
	mock.ExpectExec(`INSERT INTO studio_media_assets`).WillReturnResult(sqlmock.NewResult(1, 1))
	payload := map[string]any{
		"kind":       "image",
		"job_id":     "job-json",
		"model":      "gpt-image-1",
		"prompt":     "neon city",
		"group_id":   12,
		"group_name": "Line 2",
		"params":     map[string]any{"size": "1k"},
		"data_url":   "data:image/png;base64," + base64.StdEncoding.EncodeToString(testHandlerPNG),
	}
	rawJSON, err := json.Marshal(payload)
	require.NoError(t, err)

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/studio/media/archive", bytes.NewReader(rawJSON))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	require.Equal(t, http.StatusOK, w2.Code)
	var resp2 struct {
		Code int                      `json:"code"`
		Data service.StudioMediaAsset `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &resp2))
	require.Equal(t, "job-json", resp2.Data.JobID)
	require.Equal(t, 2, resp2.Data.DefaultRetentionHours)
	require.Equal(t, 0.01, resp2.Data.ExtendPricePerDay)

	// 3. Reject dangerous SVG data_url with 400
	svgPayload := map[string]any{
		"kind":     "image",
		"data_url": "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg><script>alert(1)</script></svg>`)),
	}
	rawSVG, _ := json.Marshal(svgPayload)
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/studio/media/archive", bytes.NewReader(rawSVG))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusBadRequest, w3.Code)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestStudioMediaHandlerListExtendContentRangeAndDelete(t *testing.T) {
	r, svc, mock, cleanup := setupStudioMediaHandlerTest(t, 55)
	defer cleanup()

	now := time.Now().UTC()
	exp := now.Add(12 * time.Hour)
	assetID := "asset-video-1"
	fileName := assetID + ".mp4"
	videoBytes := bytes.Repeat([]byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, 4)
	require.NoError(t, os.MkdirAll(svc.StorageDir(), 0o750))
	filePath := filepath.Join(svc.StorageDir(), fileName)
	require.NoError(t, os.WriteFile(filePath, videoBytes, 0o640))

	// 1. GET /api/v1/studio/media?kind=video
	expectHandlerSchema(mock)
	mock.ExpectQuery(`SELECT id, user_id, job_id, kind, model, prompt, group_id, group_name`).
		WithArgs(int64(55), "video", 200).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "job_id", "kind", "model", "prompt", "group_id", "group_name",
			"params_json", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
			"extended_days", "extension_spent",
		}).AddRow(
			assetID, int64(55), "job-v1", "video", "sora-2", "cat dancing", int64(5), "Video Line",
			[]byte(`{"duration":5}`), "video/mp4", fileName, int64(len(videoBytes)), now, exp, 0, 0.0,
		))

	reqList := httptest.NewRequest(http.MethodGet, "/api/v1/studio/media?kind=video", nil)
	wList := httptest.NewRecorder()
	r.ServeHTTP(wList, reqList)
	require.Equal(t, http.StatusOK, wList.Code)

	var listResp struct {
		Code int                             `json:"code"`
		Data service.StudioMediaListResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wList.Body.Bytes(), &listResp))
	require.Equal(t, 2, listResp.Data.ImageRetentionHours)
	require.Equal(t, 0.01, listResp.Data.ImageExtendPricePerDay)
	require.Equal(t, 12, listResp.Data.VideoRetentionHours)
	require.Equal(t, 0.10, listResp.Data.VideoExtendPricePerDay)
	require.Len(t, listResp.Data.Items, 1)
	signedURL := listResp.Data.Items[0].URL
	require.Contains(t, signedURL, "/api/v1/studio/media/asset-video-1/content?")

	// 2. GET /content with valid signature + Range header -> 206 Partial Content
	mock.ExpectQuery(`SELECT id, user_id, mime_type, file_name, size_bytes, created_at, expires_at`).
		WithArgs(assetID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
		}).AddRow(assetID, int64(55), "video/mp4", fileName, int64(len(videoBytes)), now, exp))

	reqRange := httptest.NewRequest(http.MethodGet, signedURL, nil)
	reqRange.Header.Set("Range", "bytes=0-7")
	wRange := httptest.NewRecorder()
	r.ServeHTTP(wRange, reqRange)
	require.Equal(t, http.StatusPartialContent, wRange.Code)
	require.Equal(t, "video/mp4", wRange.Header().Get("Content-Type"))
	require.Equal(t, "nosniff", wRange.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "private, max-age=300", wRange.Header().Get("Cache-Control"))
	require.Equal(t, videoBytes[:8], wRange.Body.Bytes())

	// 3. GET /content with tampered signature -> 401
	mock.ExpectQuery(`SELECT id, user_id, mime_type, file_name, size_bytes, created_at, expires_at`).
		WithArgs(assetID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
		}).AddRow(assetID, int64(55), "video/mp4", fileName, int64(len(videoBytes)), now, exp))

	reqBadSig := httptest.NewRequest(http.MethodGet, signedURL+"deadbeef", nil)
	wBadSig := httptest.NewRecorder()
	r.ServeHTTP(wBadSig, reqBadSig)
	require.Equal(t, http.StatusUnauthorized, wBadSig.Code)

	// 4. GET /content with owner JWT (no signature) -> 200
	mock.ExpectQuery(`SELECT id, user_id, mime_type, file_name, size_bytes, created_at, expires_at`).
		WithArgs(assetID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
		}).AddRow(assetID, int64(55), "video/mp4", fileName, int64(len(videoBytes)), now, exp))

	reqOwner := httptest.NewRequest(http.MethodGet, "/api/v1/studio/media/"+assetID+"/content", nil)
	reqOwner.Header.Set("X-Test-Auth-User", "owner")
	wOwner := httptest.NewRecorder()
	r.ServeHTTP(wOwner, reqOwner)
	require.Equal(t, http.StatusOK, wOwner.Code)
	require.Equal(t, videoBytes, wOwner.Body.Bytes())

	// 5. POST /:id/extend success (default 1 day video => $0.10)
	extendedExp := exp.Add(24 * time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT id, user_id, job_id, kind, model, prompt, group_id, group_name`).
		WithArgs(assetID, int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "job_id", "kind", "model", "prompt", "group_id", "group_name",
			"params_json", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
			"extended_days", "extension_spent",
		}).AddRow(
			assetID, int64(55), "job-v1", "video", "sora-2", "cat dancing", int64(5), "Video Line",
			[]byte(`{}`), "video/mp4", fileName, int64(len(videoBytes)), now, exp, 0, 0.0,
		))
	mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1`).
		WithArgs(0.10, int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{"balance"}).AddRow(4.90))
	mock.ExpectQuery(`UPDATE studio_media_assets\s+SET expires_at`).
		WithArgs(1, 0.10, assetID, int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{"expires_at", "extended_days", "extension_spent"}).
			AddRow(extendedExp, 1, 0.10))
	mock.ExpectCommit()

	reqExt := httptest.NewRequest(http.MethodPost, "/api/v1/studio/media/"+assetID+"/extend", bytes.NewReader([]byte(`{}`)))
	reqExt.Header.Set("Content-Type", "application/json")
	wExt := httptest.NewRecorder()
	r.ServeHTTP(wExt, reqExt)
	require.Equal(t, http.StatusOK, wExt.Code)

	var extResp struct {
		Code int                             `json:"code"`
		Data service.StudioMediaExtendResult `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wExt.Body.Bytes(), &extResp))
	require.Equal(t, 0.10, extResp.Data.Charged)
	require.Equal(t, 1, extResp.Data.Days)
	require.Equal(t, 4.90, extResp.Data.NewBalance)

	// 6. POST /:id/extend insufficient balance -> 400
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT id, user_id, job_id, kind, model, prompt, group_id, group_name`).
		WithArgs(assetID, int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "job_id", "kind", "model", "prompt", "group_id", "group_name",
			"params_json", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
			"extended_days", "extension_spent",
		}).AddRow(
			assetID, int64(55), "job-v1", "video", "sora-2", "cat dancing", int64(5), "Video Line",
			[]byte(`{}`), "video/mp4", fileName, int64(len(videoBytes)), now, exp, 0, 0.0,
		))
	mock.ExpectQuery(`UPDATE users\s+SET balance = balance - \$1`).
		WithArgs(0.30, int64(55)).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	reqExtFail := httptest.NewRequest(http.MethodPost, "/api/v1/studio/media/"+assetID+"/extend", bytes.NewReader([]byte(`{"days":3}`)))
	reqExtFail.Header.Set("Content-Type", "application/json")
	wExtFail := httptest.NewRecorder()
	r.ServeHTTP(wExtFail, reqExtFail)
	require.Equal(t, http.StatusBadRequest, wExtFail.Code)
	require.Contains(t, wExtFail.Body.String(), "余额不足，续期需要 $0.30")

	// 6b. POST /:id/extend with explicit days=0 -> 400 (must not silently charge 1 day)
	reqExtZero := httptest.NewRequest(http.MethodPost, "/api/v1/studio/media/"+assetID+"/extend", bytes.NewReader([]byte(`{"days":0}`)))
	reqExtZero.Header.Set("Content-Type", "application/json")
	wExtZero := httptest.NewRecorder()
	r.ServeHTTP(wExtZero, reqExtZero)
	require.Equal(t, http.StatusBadRequest, wExtZero.Code)

	// 6c. GET /content when DB expires_at is already past -> 404 even with valid HMAC signature
	mock.ExpectQuery(`SELECT id, user_id, mime_type, file_name, size_bytes, created_at, expires_at`).
		WithArgs(assetID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "mime_type", "file_name", "size_bytes", "created_at", "expires_at",
		}).AddRow(assetID, int64(55), "video/mp4", fileName, int64(len(videoBytes)), now.Add(-13*time.Hour), now.Add(-time.Minute)))

	reqExpired := httptest.NewRequest(http.MethodGet, signedURL, nil)
	wExpired := httptest.NewRecorder()
	r.ServeHTTP(wExpired, reqExpired)
	require.Equal(t, http.StatusNotFound, wExpired.Code)

	// 7. DELETE /:id -> { deleted: true } and file removed
	mock.ExpectQuery(`DELETE FROM studio_media_assets`).
		WithArgs(assetID, int64(55)).
		WillReturnRows(sqlmock.NewRows([]string{"file_name"}).AddRow(fileName))

	reqDel := httptest.NewRequest(http.MethodDelete, "/api/v1/studio/media/"+assetID, nil)
	wDel := httptest.NewRecorder()
	r.ServeHTTP(wDel, reqDel)
	require.Equal(t, http.StatusOK, wDel.Code)
	require.Contains(t, wDel.Body.String(), `"deleted":true`)
	_, statErr := os.Stat(filePath)
	require.True(t, os.IsNotExist(statErr))

	require.NoError(t, mock.ExpectationsWereMet())
}
