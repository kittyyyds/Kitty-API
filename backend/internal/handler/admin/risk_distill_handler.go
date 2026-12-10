package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type RiskDistillHandler struct {
	service *service.RiskDistillService
}

func NewRiskDistillHandler(svc *service.RiskDistillService) *RiskDistillHandler {
	return &RiskDistillHandler{service: svc}
}

func (h *RiskDistillHandler) Service() *service.RiskDistillService {
	if h == nil {
		return nil
	}
	return h.service
}

func (h *RiskDistillHandler) GetConfig(c *gin.Context) {
	cfg, err := h.service.GetConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

func (h *RiskDistillHandler) UpdateConfig(c *gin.Context) {
	var req service.RiskDistillUpdateInput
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

func (h *RiskDistillHandler) GetStatus(c *gin.Context) {
	status, err := h.service.GetStatus(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

func (h *RiskDistillHandler) TestPayload(c *gin.Context) {
	var req service.RiskDistillTestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	result, err := h.service.TestPayload(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *RiskDistillHandler) ResetUserStrikes(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil || userID <= 0 {
		response.BadRequest(c, "Invalid user_id")
		return
	}
	if err := h.service.ResetUserStrikes(c.Request.Context(), userID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"reset": true, "user_id": userID})
}

func (h *RiskDistillHandler) ListLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	var userID *int64
	if rawUID := c.Query("user_id"); rawUID != "" {
		if parsed, err := strconv.ParseInt(rawUID, 10, 64); err == nil && parsed > 0 {
			userID = &parsed
		}
	}
	res, err := h.service.ListLogs(c.Request.Context(), service.RiskDistillLogFilter{
		Page:     page,
		PageSize: pageSize,
		Action:   c.Query("action"),
		Layer:    c.Query("layer"),
		Category: c.Query("category"),
		UserID:   userID,
		Search:   c.Query("search"),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RiskDistillHandler) GetLog(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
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
