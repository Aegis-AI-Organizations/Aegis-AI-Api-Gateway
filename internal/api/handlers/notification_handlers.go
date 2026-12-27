package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type notificationResponse struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	WorkspaceID string                 `json:"workspace_id"`
	Payload     map[string]interface{} `json:"payload"`
	CreatedAt   string                 `json:"created_at"`
	Read        bool                   `json:"read"`
	ActionState string                 `json:"action_state"`
}

// parseNotificationPayload decodes the payload JSON object; invalid or empty input yields {}.
func parseNotificationPayload(raw string) map[string]interface{} {
	payload := map[string]interface{}{}
	if raw == "" {
		return payload
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil || decoded == nil {
		return payload
	}
	return decoded
}

// ListNotificationsHandler lists the caller's notifications with cursor pagination.
func (a *API) ListNotificationsHandler(c *gin.Context) {
	var limit int32
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit"})
			return
		}
		limit = int32(n)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.ListNotifications(ctx, limit, c.Query("before"))
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to list notifications"})
		return
	}

	notifications := make([]notificationResponse, 0, len(resp.GetNotifications()))
	for _, n := range resp.GetNotifications() {
		createdAt := ""
		if n.GetCreatedAt() != nil {
			createdAt = n.GetCreatedAt().AsTime().UTC().Format(time.RFC3339)
		}
		notifications = append(notifications, notificationResponse{
			ID: n.GetId(), Type: n.GetType(), WorkspaceID: n.GetWorkspaceId(),
			Payload: parseNotificationPayload(n.GetPayloadJson()), CreatedAt: createdAt,
			Read: n.GetRead(), ActionState: n.GetActionState(),
		})
	}
	c.JSON(http.StatusOK, gin.H{"notifications": notifications, "unread_count": resp.GetUnreadCount()})
}

// MarkNotificationsReadHandler marks selected (or all) notifications as read.
func (a *API) MarkNotificationsReadHandler(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids"`
		All bool     `json:"all"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.MarkNotificationsRead(ctx, req.IDs, req.All)
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to mark notifications as read"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread_count": resp.GetUnreadCount()})
}
