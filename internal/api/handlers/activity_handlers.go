package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const defaultActivityLimit = 20

// parseNonNegative reads an optional non-negative integer query parameter.
func parseNonNegative(c *gin.Context, name string, def int32) (int32, bool) {
	raw := c.Query(name)
	if raw == "" {
		return def, true
	}
	n, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || n < 0 {
		return 0, false
	}
	return int32(n), true
}

// ListMyActivityHandler returns the caller's own security activity.
// Raw audit details are never exposed.
func (a *API) ListMyActivityHandler(c *gin.Context) {
	limit, ok := parseNonNegative(c, "limit", defaultActivityLimit)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit"})
		return
	}
	offset, ok := parseNonNegative(c, "offset", 0)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid offset"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.ListMyActivity(ctx, limit, offset)
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.Unauthenticated {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	entries := make([]gin.H, 0, len(resp.GetEntries()))
	for _, e := range resp.GetEntries() {
		ts := ""
		if e.GetTimestamp() != nil {
			ts = e.GetTimestamp().AsTime().UTC().Format(time.RFC3339)
		}
		entries = append(entries, gin.H{
			"id":          e.GetId(),
			"action":      e.GetAction(),
			"ip_address":  e.GetIpAddress(),
			"timestamp":   ts,
			"actor_is_me": e.GetActorIsMe(),
		})
	}
	c.JSON(http.StatusOK, gin.H{"entries": entries, "total": resp.GetTotal()})
}
