package admin

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// JevModerationHandler 管理风控内容1（vm2api JEV 问答库 + Prescreen + 人性化硬规则）。
type JevModerationHandler struct {
	service *service.JevModerationService
}

func NewJevModerationHandler(svc *service.JevModerationService) *JevModerationHandler {
	return &JevModerationHandler{service: svc}
}

func (h *JevModerationHandler) Service() *service.JevModerationService {
	if h == nil {
		return nil
	}
	return h.service
}

func (h *JevModerationHandler) GetConfig(c *gin.Context) {
	cfg, err := h.service.GetConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

func (h *JevModerationHandler) UpdateConfig(c *gin.Context) {
	var req service.JevModerationUpdateInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := h.service.UpdateConfig(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

func (h *JevModerationHandler) GetStatus(c *gin.Context) {
	st, err := h.service.GetStatus(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, st)
}

func (h *JevModerationHandler) TestPayload(c *gin.Context) {
	var req service.JevModerationTestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	res, err := h.service.TestPayload(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

func (h *JevModerationHandler) ResumeKeys(c *gin.Context) {
	st, err := h.service.ResumeKeys(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, st)
}

func (h *JevModerationHandler) ListLogs(c *gin.Context) {
	page, pageSize := response.ParsePagination(c)
	filter := service.JevModerationLogFilter{
		Page:          page,
		PageSize:      pageSize,
		Action:        strings.TrimSpace(c.Query("action")),
		HitQuestionID: strings.TrimSpace(c.Query("hit_question_id")),
		Search:        strings.TrimSpace(c.Query("search")),
	}
	if rawFlagged := strings.TrimSpace(c.Query("flagged")); rawFlagged != "" {
		b, err := strconv.ParseBool(rawFlagged)
		if err != nil {
			response.BadRequest(c, "Invalid flagged")
			return
		}
		filter.Flagged = &b
	}
	if rawUID := strings.TrimSpace(c.Query("user_id")); rawUID != "" {
		uid, err := strconv.ParseInt(rawUID, 10, 64)
		if err != nil || uid <= 0 {
			response.BadRequest(c, "Invalid user_id")
			return
		}
		filter.UserID = &uid
	}
	res, err := h.service.ListLogs(c.Request.Context(), filter)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, res.Items, res.Total, res.Page, res.PageSize)
}

func (h *JevModerationHandler) GetLog(c *gin.Context) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid log id")
		return
	}
	item, err := h.service.GetLog(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}
