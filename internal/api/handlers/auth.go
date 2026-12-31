package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *API) RegisterHandler(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if err := ValidatePasswordComplexity(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	resp, err := a.GRPCClient.Register(ctx, req.Name, req.Email, req.Password, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		switch status.Code(err) {
		case codes.AlreadyExists:
			c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		case codes.InvalidArgument:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid registration"})
		default:
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Registration service unavailable"})
		}
		return
	}
	setRefreshCookie(c, resp.RefreshToken)
	c.JSON(http.StatusCreated, gin.H{"access_token": resp.AccessToken})
}

func (a *API) SwitchWorkspaceHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	resp, err := a.GRPCClient.SwitchWorkspace(ctx, c.Param("id"))
	if err != nil {
		switch status.Code(err) {
		case codes.Unauthenticated:
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		case codes.PermissionDenied, codes.NotFound:
			c.JSON(http.StatusForbidden, gin.H{"error": "Workspace unavailable"})
		default:
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Workspace service unavailable"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": resp.AccessToken})
}

func setRefreshCookie(c *gin.Context, token string) {
	secure := gin.Mode() == gin.ReleaseMode
	if secure {
		c.SetSameSite(http.SameSiteNoneMode)
	} else {
		c.SetSameSite(http.SameSiteLaxMode)
	}
	c.SetCookie("refresh_token", token, 604800, "/", "", secure, true)
}

// LoginHandler handles user login and sets the refresh token cookie.
func (a *API) LoginHandler(c *gin.Context) {
	var req struct {
		Email       string `json:"email" binding:"required"`
		Password    string `json:"password" binding:"required"`
		DeviceToken string `json:"device_token"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.Login(ctx, req.Email, req.Password, c.ClientIP(), c.GetHeader("User-Agent"), req.DeviceToken)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.Unauthenticated {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		} else if ok && st.Code() == codes.PermissionDenied {
			c.JSON(http.StatusForbidden, gin.H{"error": "Account forbidden"})
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Authentication service unavailable"})
		}
		return
	}

	if resp.MfaToken != "" {
		methods := resp.MfaMethods
		if methods == nil {
			methods = []string{}
		}
		c.JSON(http.StatusOK, gin.H{
			"requires_totp": resp.RequiresTotp,
			"mfa_methods":   methods,
			"mfa_token":     resp.MfaToken,
		})
		return
	}

	// Set Refresh Token in HttpOnly cookie
	// MaxAge: 7 days (604800 seconds)
	setRefreshCookie(c, resp.RefreshToken)

	c.JSON(http.StatusOK, sessionBody(resp.AccessToken, resp.DeviceToken))
}

// sessionBody builds a login response, adding device_token only when set.
func sessionBody(accessToken, deviceToken string) gin.H {
	body := gin.H{"access_token": accessToken}
	if deviceToken != "" {
		body["device_token"] = deviceToken
	}
	return body
}

// RefreshHandler handles token refresh using the cookie.
func (a *API) RefreshHandler(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Refresh token missing"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.Refresh(ctx, refreshToken)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && (st.Code() == codes.Unauthenticated || st.Code() == codes.PermissionDenied) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired refresh token"})
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Authentication service unavailable"})
		}
		return
	}

	// Refresh tokens rotate on every call; the client must receive the new one.
	// Only overwrite the cookie when Brain actually returned one: an older Brain
	// (mixed-version deploy/rollback) returns "", which would wipe a valid cookie.
	if resp.RefreshToken != "" {
		setRefreshCookie(c, resp.RefreshToken)
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": resp.AccessToken,
	})
}

// SetupPasswordHandler activates an invited account and sets the refresh token cookie.
func (a *API) SetupPasswordHandler(c *gin.Context) {
	var req struct {
		Token    string `json:"token" binding:"required"`
		Password string `json:"password" binding:"required,min=8"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := ValidatePasswordComplexity(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.SetupPassword(ctx, req.Token, req.Password, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.Unauthenticated {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired invitation token"})
		} else if ok && st.Code() == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invited user not found"})
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Activation service unavailable"})
		}
		return
	}

	setRefreshCookie(c, resp.RefreshToken)

	agentTokenExpiresAt := ""
	if resp.GetExpiresAt() != nil {
		agentTokenExpiresAt = resp.GetExpiresAt().AsTime().Format(time.RFC3339)
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":           resp.AccessToken,
		"agent_token":            resp.AgentToken,
		"agent_token_expires_at": agentTokenExpiresAt,
		"expires_in":             900,
	})
}

// LogoutHandler handles user logout and clears the cookie.
func (a *API) LogoutHandler(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err == nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		_, _ = a.GRPCClient.Logout(ctx, refreshToken)
	}

	// Clear the cookie
	secure := gin.Mode() == gin.ReleaseMode
	if secure {
		c.SetSameSite(http.SameSiteNoneMode)
	} else {
		c.SetSameSite(http.SameSiteLaxMode)
	}
	c.SetCookie("refresh_token", "", -1, "/", "", secure, true)

	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

// GetMeHandler retrieves the current user's profile information.
func (a *API) GetMeHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.GetMe(ctx)
	if err != nil {
		st, ok := status.FromError(err)
		if ok && st.Code() == codes.NotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		} else if ok && st.Code() == codes.Unauthenticated {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Authentication service unavailable"})
		}
		return
	}

	body := gin.H{}
	if raw, mErr := json.Marshal(resp); mErr == nil {
		_ = json.Unmarshal(raw, &body)
	}
	delete(body, "pending_security_recovery_at")
	if ts := resp.GetPendingSecurityRecoveryAt(); ts != nil {
		body["pending_security_recovery_at"] = ts.AsTime().UTC().Format(time.RFC3339)
	}
	c.JSON(http.StatusOK, body)
}

func (a *API) ForgotPasswordHandler(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	// Error intentionally discarded: the response must never reveal whether the account exists.
	_, _ = a.GRPCClient.ForgotPassword(ctx, req.Email)

	c.JSON(http.StatusOK, gin.H{"message": "Si ce compte existe, un email a été envoyé."})
}

func (a *API) ResetPasswordHandler(c *gin.Context) {
	var req struct {
		Token    string `json:"token" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if err := ValidatePasswordComplexity(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	resp, err := a.GRPCClient.ResetPassword(ctx, req.Token, req.Password)
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.Unauthenticated {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Lien invalide ou expiré"})
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Password reset service unavailable"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": resp.Success})
}
