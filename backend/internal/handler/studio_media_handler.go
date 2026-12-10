package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	studioMediaMaxMultipartOverhead = 4 << 20   // 4 MiB form metadata overhead
	studioMediaMaxJSONBodyBytes     = 128 << 20 // 128 MiB for base64 data_url uploads
)

// StudioMediaHandler serves temporary media retention, paid extension, deletion, and content delivery.
type StudioMediaHandler struct {
	service *service.StudioMediaRetentionService
}

func NewStudioMediaHandler(svc *service.StudioMediaRetentionService) *StudioMediaHandler {
	return &StudioMediaHandler{service: svc}
}

func studioMediaCaller(c *gin.Context) (int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

// List returns active temporary media assets owned by the authenticated user.
// GET /api/v1/studio/media?kind=image|video
func (h *StudioMediaHandler) List(c *gin.Context) {
	if h == nil || h.service == nil {
		response.ErrorFrom(c, service.ErrStudioMediaUnavailable)
		return
	}
	userID, ok := studioMediaCaller(c)
	if !ok {
		return
	}
	res, err := h.service.List(c.Request.Context(), userID, c.Query("kind"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	response.Success(c, res)
}

type studioMediaArchiveJSONRequest struct {
	Kind      string         `json:"kind"`
	JobID     string         `json:"job_id"`
	Model     string         `json:"model"`
	Prompt    string         `json:"prompt"`
	GroupID   int64          `json:"group_id"`
	GroupName string         `json:"group_name"`
	Params    map[string]any `json:"params"`
	DataURL   string         `json:"data_url"`
	SourceURL string         `json:"source_url"`
}

// Archive stores an image or video from multipart/form-data or JSON (data_url / source_url).
// POST /api/v1/studio/media/archive
func (h *StudioMediaHandler) Archive(c *gin.Context) {
	if h == nil || h.service == nil {
		response.ErrorFrom(c, service.ErrStudioMediaUnavailable)
		return
	}
	userID, ok := studioMediaCaller(c)
	if !ok {
		return
	}

	contentType := strings.ToLower(strings.TrimSpace(c.ContentType()))
	var input service.StudioMediaArchiveInput
	input.UserID = userID

	if strings.HasPrefix(contentType, "multipart/form-data") {
		maxUpload := service.StudioMediaMaxVideoBytes + studioMediaMaxMultipartOverhead
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpload)
		if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				response.ErrorFrom(c, service.ErrStudioMediaTooLarge)
				return
			}
			response.BadRequest(c, "解析上传表单失败")
			return
		}
		if c.Request.MultipartForm != nil {
			defer func() { _ = c.Request.MultipartForm.RemoveAll() }()
		}

		input.Kind = strings.TrimSpace(c.PostForm("kind"))
		input.JobID = strings.TrimSpace(c.PostForm("job_id"))
		input.Model = strings.TrimSpace(c.PostForm("model"))
		input.Prompt = c.PostForm("prompt")
		input.GroupName = strings.TrimSpace(c.PostForm("group_name"))
		input.DataURL = strings.TrimSpace(c.PostForm("data_url"))
		input.SourceURL = strings.TrimSpace(c.PostForm("source_url"))

		if rawGroupID := strings.TrimSpace(c.PostForm("group_id")); rawGroupID != "" {
			gid, err := strconv.ParseInt(rawGroupID, 10, 64)
			if err != nil {
				response.BadRequest(c, "无效的 group_id")
				return
			}
			input.GroupID = gid
		}
		if rawParams := strings.TrimSpace(c.PostForm("params")); rawParams != "" {
			var params map[string]any
			if err := json.Unmarshal([]byte(rawParams), &params); err != nil {
				response.BadRequest(c, "无效的 params JSON")
				return
			}
			input.Params = params
		}

		file, header, err := c.Request.FormFile("file")
		if err == nil && file != nil {
			defer func() { _ = file.Close() }()
			input.FileReader = file
			if header != nil {
				input.DeclaredMIME = header.Header.Get("Content-Type")
			}
		} else if err != nil && !errors.Is(err, http.ErrMissingFile) {
			response.BadRequest(c, "读取上传文件失败")
			return
		}
	} else {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, studioMediaMaxJSONBodyBytes)
		var req studioMediaArchiveJSONRequest
		if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				response.ErrorFrom(c, service.ErrStudioMediaTooLarge)
				return
			}
			response.BadRequest(c, "无效的 JSON 请求体")
			return
		}
		input.Kind = strings.TrimSpace(req.Kind)
		input.JobID = strings.TrimSpace(req.JobID)
		input.Model = strings.TrimSpace(req.Model)
		input.Prompt = req.Prompt
		input.GroupID = req.GroupID
		input.GroupName = strings.TrimSpace(req.GroupName)
		input.Params = req.Params
		input.DataURL = strings.TrimSpace(req.DataURL)
		input.SourceURL = strings.TrimSpace(req.SourceURL)
	}

	asset, err := h.service.Archive(c.Request.Context(), input)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, asset)
}

type studioMediaExtendRequest struct {
	Days *int `json:"days"`
}

// Extend deducts user balance atomically and extends retention of an asset by 1..30 days.
// POST /api/v1/studio/media/:id/extend
func (h *StudioMediaHandler) Extend(c *gin.Context) {
	if h == nil || h.service == nil {
		response.ErrorFrom(c, service.ErrStudioMediaUnavailable)
		return
	}
	userID, ok := studioMediaCaller(c)
	if !ok {
		return
	}
	assetID := strings.TrimSpace(c.Param("id"))
	if assetID == "" {
		response.BadRequest(c, "无效的媒体 ID")
		return
	}

	days := 1
	if c.Request.Body != nil {
		var req studioMediaExtendRequest
		err := json.NewDecoder(io.LimitReader(c.Request.Body, 1<<20)).Decode(&req)
		if err != nil && !errors.Is(err, io.EOF) {
			response.BadRequest(c, "无效的续期参数")
			return
		}
		if req.Days != nil {
			if *req.Days < service.StudioMediaMinExtendDays || *req.Days > service.StudioMediaMaxExtendDays {
				response.ErrorFrom(c, service.ErrStudioMediaInvalidDays)
				return
			}
			days = *req.Days
		}
	}

	result, err := h.service.Extend(c.Request.Context(), userID, assetID, days)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// Delete deletes a temporary media asset owned by the authenticated user.
// DELETE /api/v1/studio/media/:id
func (h *StudioMediaHandler) Delete(c *gin.Context) {
	if h == nil || h.service == nil {
		response.ErrorFrom(c, service.ErrStudioMediaUnavailable)
		return
	}
	userID, ok := studioMediaCaller(c)
	if !ok {
		return
	}
	assetID := strings.TrimSpace(c.Param("id"))
	if assetID == "" {
		response.BadRequest(c, "无效的媒体 ID")
		return
	}
	if err := h.service.Delete(c.Request.Context(), userID, assetID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// Content streams media bytes with Range support after verifying HMAC signature or JWT ownership.
// GET /api/v1/studio/media/:id/content
func (h *StudioMediaHandler) Content(c *gin.Context) {
	if h == nil || h.service == nil {
		response.ErrorFrom(c, service.ErrStudioMediaUnavailable)
		return
	}
	assetID := strings.TrimSpace(c.Param("id"))
	if assetID == "" {
		response.BadRequest(c, "无效的媒体 ID")
		return
	}

	var authUserID int64
	if subject, ok := middleware.GetAuthSubjectFromContext(c); ok && subject.UserID > 0 {
		authUserID = subject.UserID
	}

	var exp int64
	if rawExp := strings.TrimSpace(c.Query("exp")); rawExp != "" {
		parsed, err := strconv.ParseInt(rawExp, 10, 64)
		if err == nil {
			exp = parsed
		}
	}
	sig := strings.TrimSpace(c.Query("sig"))

	info, err := h.service.GetContentForServe(c.Request.Context(), assetID, authUserID, exp, sig)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	f, err := os.Open(info.FilePath)
	if err != nil {
		response.NotFound(c, "媒体不存在或已过期")
		return
	}
	defer func() { _ = f.Close() }()

	cacheControl := "private, max-age=300"
	if !info.ExpiresAt.IsZero() {
		remaining := int(time.Until(info.ExpiresAt).Seconds())
		if remaining <= 0 {
			cacheControl = "private, no-store"
		} else if remaining < 300 {
			cacheControl = fmt.Sprintf("private, max-age=%d", remaining)
		}
	}
	c.Header("Content-Type", info.MimeType)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; img-src 'self'; media-src 'self'; style-src 'unsafe-inline'; object-src 'none'; script-src 'none'")
	c.Header("Cache-Control", cacheControl)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%q", info.FileName))
	http.ServeContent(c.Writer, c.Request, info.FileName, info.ModTime, f)
}
