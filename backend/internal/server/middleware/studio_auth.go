package middleware

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// StudioGroupAuth authorizes a JWT-authenticated user against a target group_id
// by resolving or lazily provisioning a hidden system-managed internal API key,
// then running the standard gateway API-key authentication & billing pipeline.
func StudioGroupAuth(keys *service.APIKeyService, subscriptions *service.SubscriptionService, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		subject, ok := GetAuthSubjectFromContext(c)
		if !ok || subject.UserID <= 0 {
			AbortWithError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			return
		}
		groupID, err := strconv.ParseInt(c.Param("group_id"), 10, 64)
		if err != nil || groupID <= 0 {
			AbortWithError(c, http.StatusBadRequest, "INVALID_GROUP_ID", "Invalid group ID")
			return
		}
		apiKey, err := keys.EnsureStudioGroupKey(c.Request.Context(), subject.UserID, groupID)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrGroupNotAllowed):
				AbortWithError(c, http.StatusForbidden, "GROUP_NOT_ALLOWED", "You do not have access to this group")
			case errors.Is(err, service.ErrUserNotActive):
				AbortWithError(c, http.StatusUnauthorized, "USER_INACTIVE", "User account is not active")
			case errors.Is(err, service.ErrUserNotFound):
				AbortWithError(c, http.StatusUnauthorized, "USER_NOT_FOUND", "User not found")
			case errors.Is(err, service.ErrGroupNotFound):
				AbortWithError(c, http.StatusNotFound, "GROUP_NOT_FOUND", "Group not found")
			default:
				AbortWithError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to initialize studio session")
			}
			return
		}
		authenticateLoadedAPIKey(c, apiKey, keys, subscriptions, cfg)
	}
}
