package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// passkeyError maps a gRPC error to an HTTP status without leaking details.
// It is separate from sessionError so the existing mapping stays unchanged.
func passkeyError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Authentication service unavailable"})
		return
	}
	switch st.Code() {
	case codes.Unauthenticated:
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
	case codes.PermissionDenied:
		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
	case codes.InvalidArgument:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
	case codes.NotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
	case codes.ResourceExhausted:
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Authentication service unavailable"})
	}
}

// jsonObject reports whether raw is a JSON object (not null, string, array...).
func jsonObject(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) > 1 && t[0] == '{' && json.Valid(t)
}

// rawOptions returns s as raw JSON when it is a valid object, else an empty object.
func rawOptions(s string) json.RawMessage {
	if jsonObject(json.RawMessage(s)) {
		return json.RawMessage(s)
	}
	return json.RawMessage(`{}`)
}

// StartPasskeyRegistrationHandler returns WebAuthn creation options.
func (a *API) StartPasskeyRegistrationHandler(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.StartPasskeyRegistration(ctx, req.Password)
	if err != nil {
		passkeyError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"options": rawOptions(resp.OptionsJson)})
}

// FinishPasskeyRegistrationHandler verifies the attestation and stores the passkey.
func (a *API) FinishPasskeyRegistrationHandler(c *gin.Context) {
	var req struct {
		Credential json.RawMessage `json:"credential"`
		Name       string          `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || !jsonObject(req.Credential) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.FinishPasskeyRegistration(ctx, string(req.Credential), req.Name)
	if err != nil {
		passkeyError(c, err)
		return
	}
	writeProto(c, resp)
}

// ListPasskeysHandler lists the current user's passkeys.
func (a *API) ListPasskeysHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.ListPasskeys(ctx)
	if err != nil {
		passkeyError(c, err)
		return
	}
	writeProto(c, resp)
}

// DeletePasskeyHandler deletes one of the current user's passkeys.
func (a *API) DeletePasskeyHandler(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.DeletePasskey(ctx, c.Param("id"), req.Password)
	if err != nil {
		passkeyError(c, err)
		return
	}
	writeProto(c, resp)
}

// StartPasskeyLoginHandler returns WebAuthn request options. mfa_token is
// optional: absent means passwordless login.
func (a *API) StartPasskeyLoginHandler(c *gin.Context) {
	var req struct {
		MfaToken string `json:"mfa_token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.StartPasskeyLogin(ctx, req.MfaToken)
	if err != nil {
		passkeyError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"challenge_id": resp.ChallengeId, "options": rawOptions(resp.OptionsJson)})
}

// FinishPasskeyLoginHandler verifies the assertion and issues the session tokens.
func (a *API) FinishPasskeyLoginHandler(c *gin.Context) {
	var req struct {
		ChallengeID string          `json:"challenge_id" binding:"required"`
		Credential  json.RawMessage `json:"credential"`
		DeviceToken string          `json:"device_token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || !jsonObject(req.Credential) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.FinishPasskeyLogin(ctx, req.ChallengeID, string(req.Credential), c.ClientIP(), c.GetHeader("User-Agent"), req.DeviceToken)
	if err != nil {
		passkeyError(c, err)
		return
	}
	setRefreshCookie(c, resp.RefreshToken)
	c.JSON(http.StatusOK, sessionBody(resp.AccessToken, resp.DeviceToken))
}
