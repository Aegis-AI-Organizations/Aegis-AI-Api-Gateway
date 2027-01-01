package api

import (
	"log"
	"os"
	"strings"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/middleware"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/db"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"github.com/gin-gonic/gin"
)

// ConfigureTrustedProxies sets which proxies may supply X-Forwarded-For/X-Real-IP.
// TRUSTED_PROXIES is a comma-separated list of IPs/CIDRs. When unset, no proxy is
// trusted and c.ClientIP() is the direct peer address, so callers cannot forge the
// IP recorded in sessions and audit logs. Set it to the ingress/LB range in deployments.
func ConfigureTrustedProxies(r *gin.Engine) error {
	proxies := []string{}
	for _, p := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			proxies = append(proxies, p)
		}
	}
	return r.SetTrustedProxies(proxies)
}

func NewRouter(gc *agrpc.Client, rdb *db.RedisClient, mclient *db.MinioClient) *gin.Engine {
	r := gin.New()
	r.Use(middleware.AccessLogger(gin.DefaultWriter), middleware.SafeRecovery(gin.DefaultErrorWriter))

	if err := ConfigureTrustedProxies(r); err != nil {
		log.Fatalf("invalid TRUSTED_PROXIES: %v", err)
	}

	// Apply CORS middleware
	r.Use(middleware.CORSMiddleware())

	// Apply Rate Limiting (Distributed via Redis)
	r.Use(middleware.RedisRateLimiter(rdb))

	h := &handlers.API{
		GRPCClient: gc,
		Redis:      rdb,
		Topology:   handlers.NewNeo4jTopologyServiceFromEnv(),
	}

	mh := &handlers.MinioHandler{
		MinioClient: mclient,
	}

	// Basic public health check (Root level for K8s)
	r.GET("/health", h.HealthHandler)
	r.GET("/install.sh", h.InstallScriptHandler)

	// Global API Group
	api := r.Group("/api")
	{
		api.GET("/health", h.HealthHandler)
		api.GET("/", h.RootHandler)

		// Public Auth routes
		api.POST("/auth/register", h.RegisterHandler)
		api.POST("/auth/login", h.LoginHandler)
		api.POST("/auth/refresh", h.RefreshHandler)
		api.POST("/auth/setup-password", h.SetupPasswordHandler)
		api.POST("/auth/forgot-password", h.ForgotPasswordHandler)
		api.POST("/auth/reset-password", h.ResetPasswordHandler)
		api.POST("/auth/recovery/request", h.RequestSecurityRecoveryHandler)
		api.GET("/auth/recovery/status", h.GetSecurityRecoveryHandler)
		api.POST("/auth/recovery/cancel", h.CancelSecurityRecoveryHandler)
		api.POST("/auth/recovery/complete", h.CompleteSecurityRecoveryHandler)
		api.POST("/auth/login/totp", h.VerifyTotpLoginHandler)
		api.POST("/auth/passkey/login/start", h.StartPasskeyLoginHandler)
		api.POST("/auth/passkey/login/finish", h.FinishPasskeyLoginHandler)

		// Protected routes group
		auth := api.Group("/")
		auth.Use(middleware.NewAuthMiddleware(rdb), middleware.ResolveWorkspaceRole(gc))
		{
			auth.POST("/auth/stream-ticket", middleware.RequirePermission(middleware.ScopeAuthRead), middleware.UserRateLimiter(rdb, "stream-ticket", 20), h.StreamTicketHandler)
			auth.POST("/auth/logout", middleware.RequirePermission(middleware.ScopeAuthRead), h.LogoutHandler)
			auth.GET("/auth/me", middleware.RequirePermission(middleware.ScopeAuthRead), h.GetMeHandler)
			auth.GET("/auth/sessions", middleware.RequirePermission(middleware.ScopeAuthRead), h.ListSessionsHandler)
			auth.GET("/auth/activity", middleware.RequirePermission(middleware.ScopeAuthRead), h.ListMyActivityHandler)
			auth.POST("/auth/sessions/:id/revoke", middleware.RequirePermission(middleware.ScopeAuthWrite), h.RevokeSessionHandler)
			auth.POST("/auth/sessions/revoke-others", middleware.RequirePermission(middleware.ScopeAuthWrite), h.RevokeOtherSessionsHandler)
			auth.POST("/auth/totp/enroll/start", middleware.RequirePermission(middleware.ScopeAuthRead), h.StartTotpEnrollmentHandler)
			auth.POST("/auth/totp/enroll/confirm", middleware.RequirePermission(middleware.ScopeAuthWrite), h.ConfirmTotpEnrollmentHandler)
			auth.POST("/auth/totp/disable", middleware.RequirePermission(middleware.ScopeAuthWrite), h.DisableTotpHandler)
			auth.POST("/auth/totp/recovery/regenerate", middleware.RequirePermission(middleware.ScopeAuthWrite), h.RegenerateRecoveryCodesHandler)
			auth.POST("/auth/passkey/register/start", middleware.RequirePermission(middleware.ScopeAuthWrite), h.StartPasskeyRegistrationHandler)
			auth.POST("/auth/passkey/register/finish", middleware.RequirePermission(middleware.ScopeAuthWrite), h.FinishPasskeyRegistrationHandler)
			auth.GET("/auth/passkeys", middleware.RequirePermission(middleware.ScopeAuthRead), h.ListPasskeysHandler)
			auth.DELETE("/auth/passkeys/:id", middleware.RequirePermission(middleware.ScopeAuthWrite), h.DeletePasskeyHandler)
			auth.POST("/workspaces/:id/select", middleware.RequirePermission(middleware.ScopeAuthRead), h.SwitchWorkspaceHandler)

			// User profile management
			auth.PUT("/users/me/profile", middleware.RequirePermission(middleware.ScopeAuthRead), h.UpdateProfileHandler)
			auth.DELETE("/users/me/profile/avatar", middleware.RequirePermission(middleware.ScopeAuthRead), h.RemoveAvatarHandler)
			auth.PUT("/users/me/email", middleware.RequirePermission(middleware.ScopeAuthRead), h.UpdateEmailHandler)
			auth.PUT("/users/me/password", middleware.RequirePermission(middleware.ScopeAuthRead), h.UpdatePasswordHandler)
			auth.GET("/users", middleware.RequirePermission(middleware.ScopeUserRead), h.ListTenantUsersHandler)
			auth.POST("/users/invitations", middleware.RequirePermission(middleware.ScopeUserWrite), h.InviteTenantUserHandler)
			auth.PATCH("/users/:id/role", middleware.RequirePermission(middleware.ScopeUserWrite), h.UpdateTenantUserRoleHandler)
			auth.PATCH("/users/:id/status", middleware.RequirePermission(middleware.ScopeUserWrite), h.UpdateTenantUserStatusHandler)
			auth.DELETE("/users/:id", middleware.RequirePermission(middleware.ScopeUserWrite), h.DeactivateTenantUserHandler)

			// Company management
			auth.GET("/companies/me", middleware.RequirePermission(middleware.ScopeCompanyRead), h.GetCurrentCompanyHandler)
			auth.PUT("/companies/me", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.UpdateCurrentCompanyHandler)
			auth.GET("/companies", middleware.RequirePermission(middleware.ScopeCompanyRead), h.ListCompaniesHandler)
			auth.POST("/companies", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.CreateCompanyHandler)
			auth.POST("/companies/onboard", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.OnboardCompanyHandler)
			auth.POST("/companies/me/agent-token/rotate", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.RotateAgentTokenHandler)
			auth.POST("/companies/me/agent-token/revoke", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.RevokeAgentTokenHandler)

			// Workspace management
			auth.GET("/workspaces", middleware.RequirePermission(middleware.ScopeCompanyRead), h.ListWorkspacesHandler)
			auth.POST("/workspaces", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.CreateWorkspaceHandler)
			auth.PATCH("/workspaces/me/visibility", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.SetWorkspaceVisibilityHandler)
			auth.POST("/workspaces/me/invitations", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.InviteWorkspaceMemberHandler)
			auth.POST("/workspaces/invitations/accept", middleware.RequirePermission(middleware.ScopeAuthRead), h.AcceptWorkspaceInvitationHandler)
			auth.GET("/workspaces/invitations/:id", middleware.RequirePermission(middleware.ScopeAuthRead), h.GetWorkspaceInvitationHandler)
			auth.POST("/workspaces/invitations/:id/accept", middleware.RequirePermission(middleware.ScopeAuthRead), h.AcceptWorkspaceInvitationByIDHandler)
			auth.POST("/workspaces/invitations/:id/decline", middleware.RequirePermission(middleware.ScopeAuthRead), h.DeclineWorkspaceInvitationHandler)
			auth.GET("/notifications", middleware.RequirePermission(middleware.ScopeAuthRead), h.ListNotificationsHandler)
			auth.POST("/notifications/read", middleware.RequirePermission(middleware.ScopeAuthRead), h.MarkNotificationsReadHandler)
			auth.GET("/workspaces/me/members", middleware.RequirePermission(middleware.ScopeCompanyRead), h.ListWorkspaceMembersHandler)
			auth.PATCH("/workspaces/me/members/:id", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.UpdateWorkspaceMemberHandler)
			auth.DELETE("/workspaces/me/members/:id", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.RemoveWorkspaceMemberHandler)
			auth.POST("/auth/recovery/cancel-mine", middleware.RequirePermission(middleware.ScopeAuthWrite), h.CancelMySecurityRecoveryHandler)
			auth.POST("/workspaces/me/members/:id/reset-security", middleware.RequirePermission(middleware.ScopeCompanyWrite), h.ResetMemberSecurityHandler)

			// Agent status routes for the dashboard
			auth.GET("/agents", middleware.RequirePermission(middleware.ScopeCompanyRead), h.ListAgentsHandler)
			auth.GET("/agents/status", middleware.RequirePermission(middleware.ScopeCompanyRead), h.GetAgentStatusSummaryHandler)

			// Administrative search
			admin := auth.Group("/admin")
			{
				admin.GET("/companies", middleware.RequirePermission(middleware.ScopeCompanyRead), h.SearchCompaniesHandler)
				admin.GET("/users", middleware.RequirePermission(middleware.ScopeAuthRead), h.SearchUsersHandler)
				admin.POST("/users", middleware.RequirePermission(middleware.ScopeUserWrite), h.CreateUserHandler)
				admin.PATCH("/users/:id/role", middleware.RequirePermission(middleware.ScopeUserWrite), h.UpdateTenantUserRoleHandler)
				admin.PATCH("/users/:id/status", middleware.RequirePermission(middleware.ScopeUserWrite), h.UpdateTenantUserStatusHandler)
				admin.GET("/teams/stream", middleware.RequirePermission(middleware.ScopeCompanyRead), h.TeamStreamHandler)
				admin.GET("/audit-logs", middleware.RequirePermission(middleware.ScopeCompanyRead), h.ListAuditLogsHandler)
				admin.GET("/topology/latest", middleware.RequirePermission(middleware.ScopeAdminRead), h.GetTopologyDebugHandler)
			}

			// Scan routes
			auth.POST("/scans", middleware.RequirePermission(middleware.ScopeScanWrite), h.CreateScanHandler)
			auth.GET("/scans", middleware.RequirePermission(middleware.ScopeScanRead), h.GetScansHandler)
			auth.GET("/scans/:id", middleware.RequirePermission(middleware.ScopeScanRead), h.GetScanByIDHandler)
			auth.GET("/scans/:id/vulnerabilities", middleware.RequirePermission(middleware.ScopeVulnerabilityRead), h.GetVulnerabilitiesHandler)
			auth.GET("/scans/:id/report", middleware.RequirePermission(middleware.ScopeReportRead), h.GetScanReportHandler)
			auth.GET("/topology", middleware.RequirePermission(middleware.ScopeTopologyRead), h.GetTopologyHandler)
			auth.GET("/topology/latest", middleware.RequirePermission(middleware.ScopeTopologyRead), h.GetTopologyHandler)
			auth.GET("/infrastructure/topology", middleware.RequirePermission(middleware.ScopeTopologyRead), h.GetTopologyHandler)

			// Billing routes
			auth.GET("/billing/balance", middleware.RequireAnyRole(types.RoleOwner, types.RoleSuperAdmin), middleware.RequirePermission(middleware.ScopeBillingRead), h.GetBalanceHandler)
			auth.GET("/billing/ledger", middleware.RequireAnyRole(types.RoleOwner, types.RoleSuperAdmin), middleware.RequirePermission(middleware.ScopeBillingRead), h.GetLedgerHandler)
			auth.GET("/billing/stats", middleware.RequireAnyRole(types.RoleOwner, types.RoleSuperAdmin), middleware.RequirePermission(middleware.ScopeBillingRead), h.GetUsageStatsHandler)

			// Admin billing adjustment and management
			admin.POST("/companies/:id/agent-token/rotate", middleware.RequirePermission(middleware.ScopeAdminWrite), h.AdminRotateAgentTokenHandler)
			admin.POST("/companies/:id/agent-token/revoke", middleware.RequirePermission(middleware.ScopeAdminWrite), h.AdminRevokeAgentTokenHandler)
			admin.POST("/companies/:id/tokens/adjust", middleware.RequirePermission(middleware.ScopeAdminWrite), h.AdjustTokensHandler)
			admin.GET("/companies/:id/billing/balance", middleware.RequireAnyRole(types.RoleSuperAdmin), middleware.RequirePermission(middleware.ScopeAdminRead), h.GetBalanceHandler)
			admin.GET("/companies/:id/billing/ledger", middleware.RequireAnyRole(types.RoleSuperAdmin), middleware.RequirePermission(middleware.ScopeAdminRead), h.GetLedgerHandler)
			admin.GET("/companies/:id/billing/stats", middleware.RequireAnyRole(types.RoleSuperAdmin), middleware.RequirePermission(middleware.ScopeAdminRead), h.GetUsageStatsHandler)

			// Vulnerability routes
			auth.GET("/vulnerabilities/:id/evidences", middleware.RequirePermission(middleware.ScopeVulnerabilityRead), h.GetEvidencesHandler)

			// Streaming routes
			auth.GET("/scans/stream", middleware.RequirePermission(middleware.ScopeScanRead), h.ScanStreamHandler)
			auth.GET("/scans/:id/stream", middleware.RequirePermission(middleware.ScopeScanRead), h.ScanStreamHandler)

			// File storage (MinIO)
			auth.GET("/storage/upload-url", mh.GetUploadURLHandler)
		}

		agent := api.Group("/agents")
		agent.Use(middleware.AgentAuthMiddleware(gc, rdb))
		agent.Use(middleware.AgentRateLimiter(rdb))
		{
			agent.POST("/register", h.RegisterAgentHandler)
			agent.POST("/:id/status", h.UpdateAgentStatusHandler)
			agent.GET("/:id/upload-url", h.GetUploadLinkHandler)
		}
	}

	return r
}

func Start(gc *agrpc.Client, rdb *db.RedisClient, mclient *db.MinioClient) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := NewRouter(gc, rdb, mclient)

	log.Printf("🌍 Aegis AI Web API Gateway (Gin) listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
