package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// StartTotpEnrollmentHandler generates a new TOTP secret for the current user.
func (a *API) StartTotpEnrollmentHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.StartTotpEnrollment(ctx)
	if err != nil {
		sessionError(c, err)
		return
	}
	writeProto(c, resp)
}

// ConfirmTotpEnrollmentHandler confirms and enables TOTP for the current user.
func (a *API) ConfirmTotpEnrollmentHandler(c *gin.Context) {
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.ConfirmTotpEnrollment(ctx, req.Code)
	if err != nil {
		sessionError(c, err)
		return
	}
	writeProto(c, resp)
}

// DisableTotpHandler disables TOTP for the current user.
func (a *API) DisableTotpHandler(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required"`
		Code     string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.DisableTotp(ctx, req.Password, req.Code)
	if err != nil {
		sessionError(c, err)
		return
	}
	writeProto(c, resp)
}

// RegenerateRecoveryCodesHandler replaces the current user's recovery codes.
func (a *API) RegenerateRecoveryCodesHandler(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required"`
		Code     string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.RegenerateRecoveryCodes(ctx, req.Password, req.Code)
	if err != nil {
		sessionError(c, err)
		return
	}
	writeProto(c, resp)
}

// VerifyTotpLoginHandler completes a login that requires a TOTP code, using the
// short-lived mfa_token issued by LoginHandler in place of credentials.
func (a *API) VerifyTotpLoginHandler(c *gin.Context) {
	var req struct {
		MfaToken    string `json:"mfa_token" binding:"required"`
		Code        string `json:"code" binding:"required"`
		DeviceToken string `json:"device_token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.VerifyTotpLogin(ctx, req.MfaToken, req.Code, c.ClientIP(), c.GetHeader("User-Agent"), req.DeviceToken)
	if err != nil {
		sessionError(c, err)
		return
	}

	setRefreshCookie(c, resp.RefreshToken)
	c.JSON(http.StatusOK, sessionBody(resp.AccessToken, resp.DeviceToken))
}
