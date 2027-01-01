package handlers

import (
	"net/http"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/middleware"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"github.com/gin-gonic/gin"
)

// StreamTicketHandler issues a short-lived single-use ticket for opening an SSE stream.
func (a *API) StreamTicketHandler(c *gin.Context) {
	if a.Redis == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ticket service unavailable"})
		return
	}
	token := c.GetString(string(types.TokenKey))
	ticket, err := middleware.IssueStreamTicket(c.Request.Context(), a.Redis, token)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ticket service unavailable"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"ticket":     ticket,
		"expires_in": int(middleware.StreamTicketTTL.Seconds()),
	})
}
