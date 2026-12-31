package handlers

import (
	"net/http"
	"strconv"

	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListAuditLogsHandler retrieves system audit logs via Brain gRPC.
func (a *API) ListAuditLogsHandler(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")
	workspaceID := c.Query("workspace_id")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	resp, err := a.GRPCClient.ListAuditLogs(c.Request.Context(), int32(limit), int32(offset), workspaceID)
	if err != nil {
		switch status.Code(err) {
		case codes.PermissionDenied:
			c.JSON(http.StatusForbidden, gin.H{"error": "Access to these audit logs is not allowed"})
		case codes.InvalidArgument:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid audit log request"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve audit logs"})
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

type CompanySearchResult struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	DeploymentToken string `json:"deployment_token"`
	OwnerEmail      string `json:"owner_email"`
	AvatarURL       string `json:"avatar_url"`
}

type UserSearchResult struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	WorkspaceID string `json:"workspace_id"`
	AvatarURL   string `json:"avatar_url"`
	IsActive    bool   `json:"is_active"`
}

func userSummaryIsActive(user *v1.CompanySummary) bool {
	return user.OrgType != v1.OrganizationType_ORGANIZATION_TYPE_UNSPECIFIED
}

// SearchCompaniesHandler searches for companies by name or ID via Brain gRPC.
func (a *API) SearchCompaniesHandler(c *gin.Context) {
	query := c.Query("search")

	companies, err := a.GRPCClient.SearchCompanies(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search companies via Brain"})
		return
	}

	results := make([]CompanySearchResult, 0, len(companies))
	for _, res := range companies {
		results = append(results, CompanySearchResult{
			ID:              res.Id,
			Name:            res.Name,
			DeploymentToken: res.DeploymentToken,
			OwnerEmail:      res.OwnerEmail,
			AvatarURL:       res.AvatarUrl,
		})
	}

	c.JSON(http.StatusOK, results)
}

// SearchUsersHandler searches for users by name, email, or ID via Brain gRPC.
func (a *API) SearchUsersHandler(c *gin.Context) {
	query := c.Query("search")
	workspaceID := c.Query("workspace_id")

	users, err := a.GRPCClient.SearchUsers(c.Request.Context(), query, workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search users via Brain"})
		return
	}

	results := make([]UserSearchResult, 0, len(users))
	for _, u := range users {
		results = append(results, UserSearchResult{
			ID:          u.Id,
			Name:        u.Name,
			Email:       u.OwnerEmail,      // mapped from response
			Role:        u.DeploymentToken, // mapped from response
			WorkspaceID: u.OwnerId,         // mapped from response
			AvatarURL:   u.AvatarUrl,
			IsActive:    userSummaryIsActive(u),
		})
	}

	c.JSON(http.StatusOK, results)
}

// CreateUserHandler creates a new user via Brain gRPC proxy.
func (a *API) CreateUserHandler(c *gin.Context) {
	var req struct {
		Name      string `json:"name" binding:"required"`
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password"`
		Role      string `json:"role" binding:"required"`
		CompanyID string `json:"company_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	resp, err := a.GRPCClient.AdminCreateUser(c.Request.Context(), req.Name, req.Email, req.Password, req.Role, req.CompanyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":      resp.Id,
		"message": "Utilisateur créé avec succès",
	})
}
