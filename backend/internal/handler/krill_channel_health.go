package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
)

func (h *OpenAIGatewayHandler) KrillChannelHealth(c *gin.Context) {
	apiKey, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || apiKey.GroupID == nil || !apiKey.IsActive() {
		c.Status(http.StatusNotFound)
		return
	}
	state, err := h.gatewayService.KrillChannelHealth(c.Request.Context(), apiKey.GroupID)
	if err != nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	if state == "" {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, gin.H{"group_id": *apiKey.GroupID, "state": state})
}
