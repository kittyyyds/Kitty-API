package admin

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *AccountHandler) StartIntelligenceTest(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	var in service.AccountIntelligenceInput
	if c.ShouldBindJSON(&in) != nil {
		response.BadRequest(c, "Invalid test input")
		return
	}
	result, err := h.accountTestService.StartAccountIntelligence(c.Request.Context(), id, in)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Accepted(c, result)
}
func (h *AccountHandler) IntelligenceHistory(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	if _, err = h.adminService.GetAccount(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	result, err := h.accountTestService.AccountIntelligenceHistory(c.Request.Context(), []int64{id}, limit, offset)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, result)
}
func parseIntelligenceAccountIDs(raw string) ([]int64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, false
	}
	parts := strings.Split(raw, ",")
	if len(parts) > 100 {
		return nil, false
	}
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		id, e := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if e != nil || id <= 0 {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, len(ids) > 0
}

func (h *AccountHandler) IntelligenceRecent(c *gin.Context) {
	ids, ok := parseIntelligenceAccountIDs(c.Query("ids"))
	if !ok {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	result, err := h.accountTestService.AccountIntelligenceHistory(c.Request.Context(), ids, 20, 0)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, result)
}

func (h *AccountHandler) IntelligenceSchedulesBatch(c *gin.Context) {
	ids, ok := parseIntelligenceAccountIDs(c.Query("ids"))
	if !ok {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	result, err := h.accountTestService.GetIntelligenceSchedulesBatch(c.Request.Context(), ids)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, result)
}

func (h *AccountHandler) GetIntelligenceSchedule(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	result, err := h.accountTestService.GetIntelligenceSchedule(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, result)
}
func (h *AccountHandler) SaveIntelligenceSchedule(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	var in struct {
		service.AccountIntelligenceSchedule
		RunNow bool `json:"run_now"`
	}
	if c.ShouldBindJSON(&in) != nil {
		response.BadRequest(c, "Invalid schedule input")
		return
	}
	result, err := h.accountTestService.SaveIntelligenceScheduleWithOptions(c.Request.Context(), id, in.AccountIntelligenceSchedule, in.RunNow)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, result)
}
