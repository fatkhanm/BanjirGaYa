package handlers

import (
	"net/http"

	"github.com/banjirGaYa/backend/internal/services"
	"github.com/gin-gonic/gin"
)

// UsageHandler serves usage-tracking status endpoints.
type UsageHandler struct {
	svc *services.UsageService
}

func NewUsageHandler(svc *services.UsageService) *UsageHandler {
	return &UsageHandler{svc: svc}
}

// GET /api/v1/usage/status
// Returns the free-check status for the caller's IP address.
func (h *UsageHandler) Status(c *gin.Context) {
	ip := c.ClientIP()
	status := h.svc.GetStatus(c.Request.Context(), ip)
	c.JSON(http.StatusOK, status)
}
