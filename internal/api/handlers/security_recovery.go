package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// securityRecoveryError maps a Brain error to a stable, generic body; it never echoes error details,
// which could carry tokens or passwords.
func securityRecoveryError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Service unavailable"})
		return
	}
	switch st.Code() {
	case codes.Unauthenticated:
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_password"})
	case codes.InvalidArgument:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
	case codes.NotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
	case codes.FailedPrecondition:
		c.JSON(http.StatusConflict, gin.H{"error": "Operation not allowed"})
	case codes.ResourceExhausted:
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Service unavailable"})
	}
}

// RequestSecurityRecoveryHandler starts a delayed second-factor recovery. Always neutral, except throttling/outage.
func (a *API) RequestSecurityRecoveryHandler(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if _, err := a.GRPCClient.RequestSecurityRecovery(ctx, req.Email); err != nil {
		if st, ok := status.FromError(err); ok && (st.Code() == codes.ResourceExhausted || st.Code() == codes.Unavailable) {
			securityRecoveryError(c, err)
			return
		}
		// Anything else is swallowed: the answer must not reveal whether the account exists.
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GetSecurityRecoveryHandler returns the state of a recovery request identified by its emailed token.
func (a *API) GetSecurityRecoveryHandler(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	resp, err := a.GRPCClient.GetSecurityRecovery(ctx, token)
	if err != nil {
		securityRecoveryError(c, err)
		return
	}
	body := gin.H{"status": resp.GetStatus()}
	if ts := resp.GetExecutableAt(); ts != nil {
		body["executable_at"] = ts.AsTime().UTC().Format(time.RFC3339)
	}
	if ts := resp.GetExpiresAt(); ts != nil {
		body["expires_at"] = ts.AsTime().UTC().Format(time.RFC3339)
	}
	c.JSON(http.StatusOK, body)
}

// CancelSecurityRecoveryHandler cancels a request from the link in the email.
func (a *API) CancelSecurityRecoveryHandler(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	resp, err := a.GRPCClient.CancelSecurityRecovery(ctx, req.Token)
	if err != nil {
		securityRecoveryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": resp.GetSuccess()})
}

// CompleteSecurityRecoveryHandler wipes the second factors once the delay has elapsed.
func (a *API) CompleteSecurityRecoveryHandler(c *gin.Context) {
	var req struct {
		Token    string `json:"token" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	resp, err := a.GRPCClient.CompleteSecurityRecovery(ctx, req.Token, req.Password)
	if err != nil {
		securityRecoveryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": resp.GetSuccess()})
}

// CancelMySecurityRecoveryHandler cancels the caller's own pending requests.
func (a *API) CancelMySecurityRecoveryHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	resp, err := a.GRPCClient.CancelMySecurityRecovery(ctx)
	if err != nil {
		securityRecoveryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"cancelled_count": resp.GetCancelledCount()})
}
