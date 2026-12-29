package handlers

import (
	"context"
	"net/http"
	"time"

	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func workspaceErrorStatus(err error) int {
	switch status.Code(err) {
	case codes.NotFound:
		return http.StatusNotFound
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.FailedPrecondition, codes.AlreadyExists:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

type workspaceSummaryResponse struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Visibility string `json:"visibility"`
	Role       string `json:"role"`
	Active     bool   `json:"active"`
}

func workspaceSummaryJSON(w *v1.WorkspaceSummary) workspaceSummaryResponse {
	return workspaceSummaryResponse{
		ID: w.GetId(), Name: w.GetName(), Visibility: w.GetVisibility(),
		Role: w.GetRole(), Active: w.GetActive(),
	}
}

// ListWorkspacesHandler lists the authenticated user's workspace memberships.
func (a *API) ListWorkspacesHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.ListWorkspaces(ctx)
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to list workspaces"})
		return
	}

	workspaces := make([]workspaceSummaryResponse, 0, len(resp.GetWorkspaces()))
	for _, w := range resp.GetWorkspaces() {
		workspaces = append(workspaces, workspaceSummaryJSON(w))
	}
	c.JSON(http.StatusOK, gin.H{"workspaces": workspaces})
}

// CreateWorkspaceHandler creates a new private or shared workspace owned by the caller.
func (a *API) CreateWorkspaceHandler(c *gin.Context) {
	var req struct {
		Name       string `json:"name" binding:"required"`
		Visibility string `json:"visibility" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.CreateWorkspace(ctx, req.Name, req.Visibility)
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to create workspace"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"workspace": workspaceSummaryJSON(resp.GetWorkspace())})
}

// SetWorkspaceVisibilityHandler converts the active workspace between private and shared.
func (a *API) SetWorkspaceVisibilityHandler(c *gin.Context) {
	var req struct {
		Visibility string `json:"visibility" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.SetWorkspaceVisibility(ctx, req.Visibility)
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to update workspace visibility"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"workspace": workspaceSummaryJSON(resp.GetWorkspace())})
}

// InviteWorkspaceMemberHandler invites a member into the active shared workspace.
func (a *API) InviteWorkspaceMemberHandler(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
		Role  string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.InviteWorkspaceMember(ctx, req.Email, req.Role)
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to invite workspace member"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"invitation_token": resp.GetInvitationToken()})
}

// AcceptWorkspaceInvitationHandler accepts a pending workspace invitation for the caller.
func (a *API) AcceptWorkspaceInvitationHandler(c *gin.Context) {
	var req struct {
		InvitationToken string `json:"invitation_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.AcceptWorkspaceInvitation(ctx, req.InvitationToken)
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to accept workspace invitation"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"workspace": workspaceSummaryJSON(resp.GetWorkspace())})
}

// ListWorkspaceMembersHandler lists the members of the active workspace.
func (a *API) ListWorkspaceMembersHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.ListWorkspaceMembers(ctx)
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to list workspace members"})
		return
	}

	type memberResponse struct {
		UserID string `json:"user_id"`
		Email  string `json:"email"`
		Role   string `json:"role"`
		// SecurityResettable is true when the caller (owner) may reset this member's security.
		SecurityResettable bool `json:"security_resettable,omitempty"`
	}
	members := make([]memberResponse, 0, len(resp.GetMembers()))
	for _, member := range resp.GetMembers() {
		members = append(members, memberResponse{UserID: member.GetUserId(), Email: member.GetEmail(), Role: member.GetRole(), SecurityResettable: member.GetSecurityResettable()})
	}
	c.JSON(http.StatusOK, gin.H{"members": members})
}

// UpdateWorkspaceMemberHandler changes a member's role inside the active workspace.
func (a *API) UpdateWorkspaceMemberHandler(c *gin.Context) {
	var req struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.UpdateWorkspaceMember(ctx, c.Param("id"), req.Role)
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to update workspace member"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"user_id": resp.GetMember().GetUserId(),
		"role":    resp.GetMember().GetRole(),
	})
}

// RemoveWorkspaceMemberHandler removes a member from the active workspace.
func (a *API) RemoveWorkspaceMemberHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.RemoveWorkspaceMember(ctx, c.Param("id"))
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to remove workspace member"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": resp.GetSuccess()})
}

// resetSecurityError maps a gRPC error to an HTTP status without leaking details.
// It is separate from workspaceErrorStatus so the existing mapping stays unchanged.
func resetSecurityError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Service unavailable"})
		return
	}
	switch st.Code() {
	case codes.Unauthenticated:
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_password"})
	case codes.PermissionDenied:
		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
	case codes.InvalidArgument:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
	case codes.NotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
	case codes.FailedPrecondition:
		c.JSON(http.StatusConflict, gin.H{"error": "Operation not allowed for this member"})
	case codes.ResourceExhausted:
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Service unavailable"})
	}
}

// ResetMemberSecurityHandler lets a workspace owner reset a member's TOTP, passkeys and recovery codes.
func (a *API) ResetMemberSecurityHandler(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if _, err := a.GRPCClient.ResetMemberSecurity(ctx, c.Param("id"), req.Password); err != nil {
		resetSecurityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GetWorkspaceInvitationHandler returns the details of a pending invitation addressed to the caller.
func (a *API) GetWorkspaceInvitationHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.GetWorkspaceInvitation(ctx, c.Param("id"))
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to get workspace invitation"})
		return
	}
	expiresAt := ""
	if resp.GetExpiresAt() != nil {
		expiresAt = resp.GetExpiresAt().AsTime().UTC().Format(time.RFC3339)
	}
	c.JSON(http.StatusOK, gin.H{
		"id":               resp.GetId(),
		"workspace_id":     resp.GetWorkspaceId(),
		"workspace_name":   resp.GetWorkspaceName(),
		"role":             resp.GetRole(),
		"invited_by_email": resp.GetInvitedByEmail(),
		"state":            resp.GetState(),
		"expires_at":       expiresAt,
	})
}

// AcceptWorkspaceInvitationByIDHandler accepts an invitation addressed to the caller by its id.
func (a *API) AcceptWorkspaceInvitationByIDHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.AcceptWorkspaceInvitationByID(ctx, c.Param("id"))
	if err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to accept workspace invitation"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"workspace": workspaceSummaryJSON(resp.GetWorkspace())})
}

// DeclineWorkspaceInvitationHandler declines an invitation addressed to the caller.
func (a *API) DeclineWorkspaceInvitationHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if _, err := a.GRPCClient.DeclineWorkspaceInvitation(ctx, c.Param("id")); err != nil {
		c.JSON(workspaceErrorStatus(err), gin.H{"error": "Failed to decline workspace invitation"})
		return
	}
	c.Status(http.StatusNoContent)
}
