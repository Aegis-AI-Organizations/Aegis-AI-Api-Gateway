package agrpc

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
)

type Client struct {
	conn                 *grpc.ClientConn
	PingService          v1.PingServiceClient
	ScanService          v1.ScanServiceClient
	VulnerabilityService v1.VulnerabilityServiceClient
	AuthService          v1.AuthServiceClient
	WorkspaceService     v1.WorkspaceServiceClient
	NotificationService  v1.NotificationServiceClient
	BillingService       v1.BillingServiceClient
	InternalAuthService  v1.InternalAuthServiceClient
	AgentService         v1.AgentServiceClient
}

// NewUnavailableClient returns a client shell that lets the API server start
// even when Brain is temporarily unreachable. Individual calls will return
// service-not-initialized errors until a real connection is established.
func NewUnavailableClient() *Client {
	return &Client{}
}

// TLSConfig holds the paths to the certificates for mTLS.
type TLSConfig struct {
	Enable     bool
	CAPath     string
	CertPath   string
	KeyPath    string
	ServerName string
}

// WithMetadata extracts identity claims from context and injects them into gRPC metadata.
func WithMetadata(ctx context.Context) context.Context {
	md := metadata.Pairs()

	// Extract from context (matching strongly-typed keys in types package)
	if userID, ok := ctx.Value(types.UserIDKey).(string); ok {
		md.Set("user-id", userID)
	}
	if workspaceID, ok := ctx.Value(types.WorkspaceIDKey).(string); ok {
		md.Set("workspace-id", workspaceID)
	}
	if role, ok := ctx.Value(types.RoleKey).(string); ok {
		md.Set("role", role)
	}
	if token, ok := ctx.Value(types.TokenKey).(string); ok {
		md.Set("authorization", "Bearer "+token)
	}

	if md.Len() > 0 {
		return metadata.NewOutgoingContext(ctx, md)
	}
	return ctx
}

// WithClientInfo injects the real client IP and User-Agent into gRPC metadata.
// Used by public auth routes, where no JWT identity exists yet for WithMetadata.
func WithClientInfo(ctx context.Context, ip, userAgent string) context.Context {
	md := metadata.Pairs("client-ip", ip, "client-user-agent", userAgent)
	return metadata.NewOutgoingContext(ctx, md)
}

// dnsTarget ensures grpc actively re-resolves the backend's address instead
// of caching a single resolved IP for the lifetime of the connection. In
// Docker Compose / Kubernetes, a backend container restarting (crash, redeploy,
// dependency reinstall) almost always gets a new IP; without forcing the
// "dns" resolver scheme, a client that first connected (or first failed to
// connect) to the old IP can keep retrying that dead IP indefinitely instead
// of picking up the new one, leaving the client stuck until it is itself
// restarted. IP literals are left untouched since there is nothing to
// re-resolve.
func dnsTarget(addr string) string {
	if strings.Contains(addr, "://") {
		return addr
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if net.ParseIP(host) != nil {
		return addr
	}
	return "dns:///" + addr
}

func NewClient(addr string, conf TLSConfig) (*Client, error) {
	if !conf.Enable {
		return nil, fmt.Errorf("mTLS is required for Brain gRPC connections")
	}

	var opts []grpc.DialOption

	// Add keepalive parameters
	kpc := keepalive.ClientParameters{
		Time:                60 * 1000000000, // 60s
		Timeout:             20 * 1000000000, // 20s
		PermitWithoutStream: false,
	}
	opts = append(opts, grpc.WithKeepaliveParams(kpc))
	opts = append(opts, grpc.WithDefaultCallOptions(
		grpc.MaxCallSendMsgSize(50*1024*1024),
		grpc.MaxCallRecvMsgSize(50*1024*1024),
	))

	// Cap reconnect backoff well below the ~120s default. If Brain is
	// unreachable at startup (slow dep install, rolling restart) or its
	// container is recreated mid-run, the client must stop retrying a dead
	// connection within seconds, not minutes.
	opts = append(opts, grpc.WithConnectParams(grpc.ConnectParams{
		Backoff: backoff.Config{
			BaseDelay:  1 * time.Second,
			Multiplier: 1.6,
			Jitter:     0.2,
			MaxDelay:   10 * time.Second,
		},
		MinConnectTimeout: 5 * time.Second,
	}))

	creds, err := loadTLSCredentials(conf)
	if err != nil {
		return nil, fmt.Errorf("failed to load TLS credentials: %w", err)
	}
	opts = append(opts, grpc.WithTransportCredentials(creds))

	conn, err := grpc.NewClient(dnsTarget(addr), opts...)
	if err != nil {
		return nil, err
	}

	return &Client{
		conn:                 conn,
		PingService:          v1.NewPingServiceClient(conn),
		ScanService:          v1.NewScanServiceClient(conn),
		VulnerabilityService: v1.NewVulnerabilityServiceClient(conn),
		AuthService:          v1.NewAuthServiceClient(conn),
		WorkspaceService:     v1.NewWorkspaceServiceClient(conn),
		NotificationService:  v1.NewNotificationServiceClient(conn),
		BillingService:       v1.NewBillingServiceClient(conn),
		InternalAuthService:  v1.NewInternalAuthServiceClient(conn),
		AgentService:         v1.NewAgentServiceClient(conn),
	}, nil
}

func loadTLSCredentials(conf TLSConfig) (credentials.TransportCredentials, error) {
	// Load certificate of the CA who signed server's certificate
	pemServerCA, err := os.ReadFile(conf.CAPath)
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemServerCA) {
		return nil, fmt.Errorf("failed to add server CA's certificate")
	}

	// Load client's certificate and private key
	clientCert, err := tls.LoadX509KeyPair(conf.CertPath, conf.KeyPath)
	if err != nil {
		return nil, err
	}

	// Create the credentials and return it
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      certPool,
	}

	if conf.ServerName != "" {
		tlsConfig.ServerName = conf.ServerName
	}

	return credentials.NewTLS(tlsConfig), nil
}

func (c *Client) SearchCompanies(ctx context.Context, query string) ([]*v1.CompanySummary, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	authCtx := WithMetadata(ctx)
	newCtx := metadata.AppendToOutgoingContext(authCtx,
		"x-action", "list-companies",
		"x-query", query,
	)
	resp, err := c.WorkspaceService.ListCompanies(newCtx, &v1.ListCompaniesRequest{})
	if err != nil {
		return nil, err
	}
	return resp.Companies, nil
}

func (c *Client) SearchUsers(ctx context.Context, query, workspaceID string) ([]*v1.CompanySummary, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	authCtx := WithMetadata(ctx)
	newCtx := metadata.AppendToOutgoingContext(authCtx,
		"x-action", "list-users",
		"x-query", query,
		"x-workspace-id", workspaceID,
	)
	resp, err := c.WorkspaceService.ListCompanies(newCtx, &v1.ListCompaniesRequest{})
	if err != nil {
		return nil, err
	}
	return resp.Companies, nil
}

func (c *Client) AdminCreateUser(ctx context.Context, name, email, password, role, workspaceID string) (*v1.CreateCompanyResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	authCtx := WithMetadata(ctx)
	newCtx := metadata.AppendToOutgoingContext(authCtx,
		"x-action", "create-user",
		"x-user-password", password,
		"x-user-role", role,
		"x-workspace-id", workspaceID,
	)
	return c.WorkspaceService.CreateCompany(newCtx, &v1.CreateCompanyRequest{
		Name:       name,
		OwnerEmail: email,
	})
}

func (c *Client) InviteTenantUser(ctx context.Context, name, email, role, workspaceID string) (*v1.CreateCompanyResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	authCtx := WithMetadata(ctx)
	newCtx := metadata.AppendToOutgoingContext(authCtx,
		"x-action", "create-user",
		"x-user-role", role,
		"x-workspace-id", workspaceID,
	)
	return c.WorkspaceService.CreateCompany(newCtx, &v1.CreateCompanyRequest{
		Name:       name,
		OwnerEmail: email,
	})
}

func (c *Client) UpdateTenantUserRole(ctx context.Context, userID, role, workspaceID string) (*v1.CreateCompanyResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	authCtx := WithMetadata(ctx)
	newCtx := metadata.AppendToOutgoingContext(authCtx,
		"x-action", "update-user-role",
		"x-user-role", role,
		"x-workspace-id", workspaceID,
	)
	return c.WorkspaceService.CreateCompany(newCtx, &v1.CreateCompanyRequest{
		Name: userID,
	})
}

func (c *Client) DeactivateTenantUser(ctx context.Context, userID, workspaceID string) (*v1.CreateCompanyResponse, error) {
	return c.SetTenantUserActive(ctx, userID, workspaceID, false)
}

func (c *Client) SetTenantUserActive(ctx context.Context, userID, workspaceID string, isActive bool) (*v1.CreateCompanyResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	activeValue := "false"
	if isActive {
		activeValue = "true"
	}
	authCtx := WithMetadata(ctx)
	newCtx := metadata.AppendToOutgoingContext(authCtx,
		"x-action", "set-user-active",
		"x-user-active", activeValue,
		"x-workspace-id", workspaceID,
	)
	return c.WorkspaceService.CreateCompany(newCtx, &v1.CreateCompanyRequest{
		Name: userID,
	})
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) Ping(ctx context.Context) (string, error) {
	if c.PingService == nil {
		return "", fmt.Errorf("ping service not initialized")
	}
	resp, err := c.PingService.Ping(WithMetadata(ctx), &v1.PingRequest{})
	if err != nil {
		return "", err
	}
	return resp.Message, nil
}

func (c *Client) StartScan(ctx context.Context, image string, registry *v1.RegistryAuth) (*v1.StartScanResponse, error) {
	if c.ScanService == nil {
		return nil, fmt.Errorf("scan service not initialized")
	}
	resp, err := c.ScanService.StartScan(WithMetadata(ctx), &v1.StartScanRequest{TargetImage: image, Registry: registry})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Client) GetScanStatus(ctx context.Context, scanID string) (*v1.GetScanStatusResponse, error) {
	if c.ScanService == nil {
		return nil, fmt.Errorf("scan service not initialized")
	}
	return c.ScanService.GetScanStatus(WithMetadata(ctx), &v1.GetScanStatusRequest{ScanId: scanID})
}

func (c *Client) ListScans(ctx context.Context) ([]*v1.ScanDetails, error) {
	if c.ScanService == nil {
		return nil, fmt.Errorf("scan service not initialized")
	}
	resp, err := c.ScanService.ListScans(WithMetadata(ctx), &v1.ListScansRequest{})
	if err != nil {
		return nil, err
	}
	return resp.Scans, nil
}

func (c *Client) GetScanReport(ctx context.Context, scanID string) ([]byte, error) {
	if c.ScanService == nil {
		return nil, fmt.Errorf("scan service not initialized")
	}
	resp, err := c.ScanService.GetScanReport(WithMetadata(ctx), &v1.GetScanReportRequest{ScanId: scanID})
	if err != nil {
		return nil, err
	}
	return resp.PdfData, nil
}

func (c *Client) GetVulnerabilities(ctx context.Context, scanID string) ([]*v1.Vulnerability, error) {
	if c.VulnerabilityService == nil {
		return nil, fmt.Errorf("vulnerability service not initialized")
	}
	resp, err := c.VulnerabilityService.GetVulnerabilities(WithMetadata(ctx), &v1.GetVulnerabilitiesRequest{ScanId: scanID})
	if err != nil {
		return nil, err
	}
	return resp.Vulnerabilities, nil
}

func (c *Client) GetEvidences(ctx context.Context, vulnID string) ([]*v1.Evidence, error) {
	if c.VulnerabilityService == nil {
		return nil, fmt.Errorf("vulnerability service not initialized")
	}
	resp, err := c.VulnerabilityService.GetEvidences(WithMetadata(ctx), &v1.GetEvidencesRequest{VulnerabilityId: vulnID})
	if err != nil {
		return nil, err
	}
	return resp.Evidences, nil
}

func (c *Client) WatchScanStatus(ctx context.Context, scanID string) (v1.ScanService_WatchScanStatusClient, error) {
	if c.ScanService == nil {
		return nil, fmt.Errorf("scan service not initialized")
	}
	return c.ScanService.WatchScanStatus(WithMetadata(ctx), &v1.WatchScanStatusRequest{ScanId: scanID})
}

func (c *Client) Login(ctx context.Context, email, password, ip, userAgent, deviceToken string) (*v1.LoginResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.Login(WithClientInfo(ctx, ip, userAgent), &v1.LoginRequest{Email: email, Password: password, DeviceToken: deviceToken})
}

func (c *Client) Register(ctx context.Context, name, email, password, ip, userAgent string) (*v1.RegisterResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.Register(WithClientInfo(ctx, ip, userAgent), &v1.RegisterRequest{Name: name, Email: email, Password: password})
}

func (c *Client) SwitchWorkspace(ctx context.Context, id string) (*v1.SwitchWorkspaceResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.SwitchWorkspace(WithMetadata(ctx), &v1.SwitchWorkspaceRequest{WorkspaceId: id})
}

func (c *Client) ListSessions(ctx context.Context) (*v1.ListSessionsResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.ListSessions(WithMetadata(ctx), &v1.ListSessionsRequest{})
}

func (c *Client) ListMyActivity(ctx context.Context, limit, offset int32) (*v1.ListMyActivityResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.ListMyActivity(WithMetadata(ctx), &v1.ListMyActivityRequest{Limit: limit, Offset: offset})
}

func (c *Client) RevokeSession(ctx context.Context, sessionID string) (*v1.RevokeSessionResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.RevokeSession(WithMetadata(ctx), &v1.RevokeSessionRequest{SessionId: sessionID})
}

func (c *Client) RevokeOtherSessions(ctx context.Context) (*v1.RevokeOtherSessionsResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.RevokeOtherSessions(WithMetadata(ctx), &v1.RevokeOtherSessionsRequest{})
}

func (c *Client) StartTotpEnrollment(ctx context.Context) (*v1.StartTotpEnrollmentResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.StartTotpEnrollment(WithMetadata(ctx), &v1.StartTotpEnrollmentRequest{})
}

func (c *Client) ConfirmTotpEnrollment(ctx context.Context, code string) (*v1.ConfirmTotpEnrollmentResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.ConfirmTotpEnrollment(WithMetadata(ctx), &v1.ConfirmTotpEnrollmentRequest{Code: code})
}

func (c *Client) DisableTotp(ctx context.Context, password, code string) (*v1.DisableTotpResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.DisableTotp(WithMetadata(ctx), &v1.DisableTotpRequest{Password: password, Code: code})
}

func (c *Client) RegenerateRecoveryCodes(ctx context.Context, password, code string) (*v1.RegenerateRecoveryCodesResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.RegenerateRecoveryCodes(WithMetadata(ctx), &v1.RegenerateRecoveryCodesRequest{Password: password, Code: code})
}

func (c *Client) VerifyTotpLogin(ctx context.Context, mfaToken, code, ip, userAgent, deviceToken string) (*v1.VerifyTotpLoginResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.VerifyTotpLogin(WithClientInfo(ctx, ip, userAgent), &v1.VerifyTotpLoginRequest{MfaToken: mfaToken, Code: code, DeviceToken: deviceToken})
}

func (c *Client) StartPasskeyRegistration(ctx context.Context, password string) (*v1.StartPasskeyRegistrationResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.StartPasskeyRegistration(WithMetadata(ctx), &v1.StartPasskeyRegistrationRequest{Password: password})
}

func (c *Client) FinishPasskeyRegistration(ctx context.Context, credentialJSON, name string) (*v1.FinishPasskeyRegistrationResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.FinishPasskeyRegistration(WithMetadata(ctx), &v1.FinishPasskeyRegistrationRequest{CredentialJson: credentialJSON, Name: name})
}

func (c *Client) ListPasskeys(ctx context.Context) (*v1.ListPasskeysResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.ListPasskeys(WithMetadata(ctx), &v1.ListPasskeysRequest{})
}

func (c *Client) DeletePasskey(ctx context.Context, id, password string) (*v1.DeletePasskeyResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.DeletePasskey(WithMetadata(ctx), &v1.DeletePasskeyRequest{Id: id, Password: password})
}

func (c *Client) StartPasskeyLogin(ctx context.Context, mfaToken string) (*v1.StartPasskeyLoginResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.StartPasskeyLogin(WithMetadata(ctx), &v1.StartPasskeyLoginRequest{MfaToken: mfaToken})
}

func (c *Client) FinishPasskeyLogin(ctx context.Context, challengeID, credentialJSON, ip, userAgent, deviceToken string) (*v1.FinishPasskeyLoginResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.FinishPasskeyLogin(WithClientInfo(ctx, ip, userAgent), &v1.FinishPasskeyLoginRequest{ChallengeId: challengeID, CredentialJson: credentialJSON, DeviceToken: deviceToken})
}

func (c *Client) Refresh(ctx context.Context, refreshToken string) (*v1.RefreshResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.Refresh(WithMetadata(ctx), &v1.RefreshRequest{RefreshToken: refreshToken})
}

func (c *Client) Logout(ctx context.Context, refreshToken string) (*v1.LogoutResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.Logout(WithMetadata(ctx), &v1.LogoutRequest{RefreshToken: refreshToken})
}

func (c *Client) SetupPassword(ctx context.Context, invitationToken, newPassword, ip, userAgent string) (*v1.SetupPasswordResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.SetupPassword(WithClientInfo(ctx, ip, userAgent), &v1.SetupPasswordRequest{
		InvitationToken: invitationToken,
		NewPassword:     newPassword,
	})
}

func (c *Client) ForgotPassword(ctx context.Context, email string) (*v1.ForgotPasswordResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.ForgotPassword(WithMetadata(ctx), &v1.ForgotPasswordRequest{Email: email})
}

func (c *Client) ResetPassword(ctx context.Context, token, newPassword string) (*v1.ResetPasswordResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.ResetPassword(WithMetadata(ctx), &v1.ResetPasswordRequest{
		Token:       token,
		NewPassword: newPassword,
	})
}

func (c *Client) GetMe(ctx context.Context) (*v1.GetMeResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.GetMe(WithMetadata(ctx), &v1.GetMeRequest{})
}

func (c *Client) UpdateProfile(ctx context.Context, name, avatarURL string) (*v1.UpdateProfileResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.UpdateProfile(WithMetadata(ctx), &v1.UpdateProfileRequest{
		Name:      name,
		AvatarUrl: avatarURL,
	})
}

func (c *Client) UpdateEmail(ctx context.Context, newEmail string) (*v1.UpdateEmailResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.UpdateEmail(WithMetadata(ctx), &v1.UpdateEmailRequest{NewEmail: newEmail})
}

func (c *Client) UpdatePassword(ctx context.Context, oldPwd, newPwd string) (*v1.UpdatePasswordResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.UpdatePassword(WithMetadata(ctx), &v1.UpdatePasswordRequest{OldPassword: oldPwd, NewPassword: newPwd})
}

func (c *Client) RemoveAvatar(ctx context.Context) (*v1.RemoveAvatarResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.RemoveAvatar(WithMetadata(ctx), &v1.RemoveAvatarRequest{})
}

func (c *Client) ListWorkspaces(ctx context.Context) (*v1.ListWorkspacesResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.ListWorkspaces(WithMetadata(ctx), &v1.ListWorkspacesRequest{})
}

func (c *Client) CreateWorkspace(ctx context.Context, name, visibility string) (*v1.CreateWorkspaceResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.CreateWorkspace(WithMetadata(ctx), &v1.CreateWorkspaceRequest{Name: name, Visibility: visibility})
}

func (c *Client) SetWorkspaceVisibility(ctx context.Context, visibility string) (*v1.SetWorkspaceVisibilityResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.SetWorkspaceVisibility(WithMetadata(ctx), &v1.SetWorkspaceVisibilityRequest{Visibility: visibility})
}

func (c *Client) InviteWorkspaceMember(ctx context.Context, email, role string) (*v1.InviteWorkspaceMemberResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.InviteWorkspaceMember(WithMetadata(ctx), &v1.InviteWorkspaceMemberRequest{Email: email, Role: role})
}

func (c *Client) AcceptWorkspaceInvitation(ctx context.Context, invitationToken string) (*v1.AcceptWorkspaceInvitationResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.AcceptWorkspaceInvitation(WithMetadata(ctx), &v1.AcceptWorkspaceInvitationRequest{InvitationToken: invitationToken})
}

func (c *Client) ListWorkspaceMembers(ctx context.Context) (*v1.ListWorkspaceMembersResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.ListWorkspaceMembers(WithMetadata(ctx), &v1.ListWorkspaceMembersRequest{})
}

func (c *Client) UpdateWorkspaceMember(ctx context.Context, userID, role string) (*v1.UpdateWorkspaceMemberResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.UpdateWorkspaceMember(WithMetadata(ctx), &v1.UpdateWorkspaceMemberRequest{UserId: userID, Role: role})
}

func (c *Client) RemoveWorkspaceMember(ctx context.Context, userID string) (*v1.RemoveWorkspaceMemberResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.RemoveWorkspaceMember(WithMetadata(ctx), &v1.RemoveWorkspaceMemberRequest{UserId: userID})
}

func (c *Client) ResetMemberSecurity(ctx context.Context, userID, ownerPassword string) (*v1.ResetMemberSecurityResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.ResetMemberSecurity(WithMetadata(ctx), &v1.ResetMemberSecurityRequest{UserId: userID, OwnerPassword: ownerPassword})
}

func (c *Client) CreateCompany(ctx context.Context, name, ownerEmail string) (*v1.CreateCompanyResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.CreateCompany(WithMetadata(ctx), &v1.CreateCompanyRequest{Name: name, OwnerEmail: ownerEmail})
}

func (c *Client) ListCompanies(ctx context.Context) ([]*v1.CompanySummary, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	resp, err := c.WorkspaceService.ListCompanies(WithMetadata(ctx), &v1.ListCompaniesRequest{})
	if err != nil {
		return nil, err
	}
	return resp.Companies, nil
}

func (c *Client) UpdateCurrentCompany(ctx context.Context, name string, orgSize v1.OrganizationSize, orgType v1.OrganizationType) (*v1.CreateCompanyResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	authCtx := WithMetadata(ctx)
	newCtx := metadata.AppendToOutgoingContext(authCtx,
		"x-action", "update-current-company",
	)
	return c.WorkspaceService.CreateCompany(newCtx, &v1.CreateCompanyRequest{
		Name:    name,
		OrgSize: orgSize,
		OrgType: orgType,
	})
}

func (c *Client) OnboardCompany(ctx context.Context, companyName, ownerName, ownerEmail string) (*v1.OnboardCompanyResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.OnboardCompany(WithMetadata(ctx), &v1.OnboardCompanyRequest{
		CompanyName: companyName,
		OwnerName:   ownerName,
		OwnerEmail:  ownerEmail,
	})
}

func (c *Client) RotateAgentToken(ctx context.Context, workspaceID string) (*v1.RotateAgentTokenResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.RotateAgentToken(WithMetadata(ctx), &v1.RotateAgentTokenRequest{WorkspaceId: workspaceID})
}

func (c *Client) RevokeAgentToken(ctx context.Context, workspaceID string) (*v1.RevokeAgentTokenResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.RevokeAgentToken(WithMetadata(ctx), &v1.RevokeAgentTokenRequest{WorkspaceId: workspaceID})
}

func (c *Client) WatchCompanyUpdates(ctx context.Context) (v1.WorkspaceService_WatchCompanyUpdatesClient, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.WatchCompanyUpdates(WithMetadata(ctx), &v1.WatchCompanyUpdatesRequest{})
}

func (c *Client) ListAuditLogs(ctx context.Context, limit, offset int32, workspaceID string) (*v1.ListAuditLogsResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.ListAuditLogs(WithMetadata(ctx), &v1.ListAuditLogsRequest{
		Limit:       limit,
		Offset:      offset,
		WorkspaceId: workspaceID,
	})
}

func (c *Client) GetBalance(ctx context.Context, workspaceID string) (*v1.GetBalanceResponse, error) {
	if c.BillingService == nil {
		return nil, fmt.Errorf("billing service not initialized")
	}
	return c.BillingService.GetBalance(WithMetadata(ctx), &v1.GetBalanceRequest{WorkspaceId: workspaceID})
}

func (c *Client) GetLedger(ctx context.Context, workspaceID string, limit, offset int32) (*v1.GetLedgerResponse, error) {
	if c.BillingService == nil {
		return nil, fmt.Errorf("billing service not initialized")
	}
	return c.BillingService.GetLedger(WithMetadata(ctx), &v1.GetLedgerRequest{
		WorkspaceId: workspaceID,
		Limit:       limit,
		Offset:      offset,
	})
}

func (c *Client) AdjustTokens(ctx context.Context, workspaceID string, amount int64, reason string) (*v1.AdjustTokensResponse, error) {
	if c.BillingService == nil {
		return nil, fmt.Errorf("billing service not initialized")
	}
	return c.BillingService.AdjustTokens(WithMetadata(ctx), &v1.AdjustTokensRequest{
		WorkspaceId: workspaceID,
		Amount:      amount,
		Reason:      reason,
	})
}

func (c *Client) PreFlightCheck(ctx context.Context, workspaceID string, ipCount, apiCount, webappCount int32) (*v1.PreFlightCheckResponse, error) {
	if c.BillingService == nil {
		return nil, fmt.Errorf("billing service not initialized")
	}
	return c.BillingService.PreFlightCheck(WithMetadata(ctx), &v1.PreFlightCheckRequest{
		WorkspaceId: workspaceID,
		TargetConfig: &v1.TargetConfig{
			IpCount:     ipCount,
			ApiCount:    apiCount,
			WebappCount: webappCount,
		},
	})
}

func (c *Client) GetUsageStats(ctx context.Context, workspaceID string, days int32) (*v1.GetUsageStatsResponse, error) {
	if c.BillingService == nil {
		return nil, fmt.Errorf("billing service not initialized")
	}
	return c.BillingService.GetUsageStats(WithMetadata(ctx), &v1.GetUsageStatsRequest{
		WorkspaceId: workspaceID,
		Days:        days,
	})
}
func (c *Client) VerifyToken(ctx context.Context, token string) (*v1.VerifyTokenResponse, error) {
	if c.InternalAuthService == nil {
		return nil, fmt.Errorf("internal auth service not initialized")
	}
	return c.InternalAuthService.VerifyToken(ctx, &v1.VerifyTokenRequest{Token: token})
}

func (c *Client) RegisterAgent(ctx context.Context, token, name string) (*v1.RegisterAgentResponse, error) {
	if c.AgentService == nil {
		return nil, fmt.Errorf("agent service not initialized")
	}
	return c.AgentService.RegisterAgent(ctx, &v1.RegisterAgentRequest{
		Token: token,
		Name:  name,
	})
}

func (c *Client) UpdateAgentStatus(ctx context.Context, agentID, status, payloadKey string) (*v1.UpdateAgentStatusResponse, error) {
	if c.AgentService == nil {
		return nil, fmt.Errorf("agent service not initialized")
	}
	return c.AgentService.UpdateAgentStatus(ctx, &v1.UpdateAgentStatusRequest{
		AgentId:    agentID,
		Status:     status,
		PayloadKey: payloadKey,
	})
}

func (c *Client) GetUploadLink(ctx context.Context, agentID, filename string) (*v1.GetUploadLinkResponse, error) {
	if c.AgentService == nil {
		return nil, fmt.Errorf("agent service not initialized")
	}
	return c.AgentService.GetUploadLink(ctx, &v1.GetUploadLinkRequest{
		AgentId:  agentID,
		Filename: filename,
	})
}

func (c *Client) ListAgents(ctx context.Context, workspaceID string) (*v1.ListAgentsResponse, error) {
	if c.AgentService == nil {
		return nil, fmt.Errorf("agent service not initialized")
	}
	return c.AgentService.ListAgents(WithMetadata(ctx), &v1.ListAgentsRequest{
		WorkspaceId: workspaceID,
	})
}

func (c *Client) GetAgentStatusSummary(ctx context.Context, workspaceID string) (*v1.GetAgentStatusSummaryResponse, error) {
	if c.AgentService == nil {
		return nil, fmt.Errorf("agent service not initialized")
	}
	return c.AgentService.GetAgentStatusSummary(WithMetadata(ctx), &v1.GetAgentStatusSummaryRequest{
		WorkspaceId: workspaceID,
	})
}

func (c *Client) VerifyAgentSecret(ctx context.Context, agentID, secret string) (*v1.VerifyAgentSecretResponse, error) {
	if c.AgentService == nil {
		return nil, fmt.Errorf("agent service not initialized")
	}
	return c.AgentService.VerifyAgentSecret(ctx, &v1.VerifyAgentSecretRequest{
		AgentId: agentID,
		Secret:  secret,
	})
}

func (c *Client) ListNotifications(ctx context.Context, limit int32, before string) (*v1.ListNotificationsResponse, error) {
	if c.NotificationService == nil {
		return nil, fmt.Errorf("notification service not initialized")
	}
	return c.NotificationService.ListNotifications(WithMetadata(ctx), &v1.ListNotificationsRequest{Limit: limit, Before: before})
}

func (c *Client) MarkNotificationsRead(ctx context.Context, ids []string, all bool) (*v1.MarkNotificationsReadResponse, error) {
	if c.NotificationService == nil {
		return nil, fmt.Errorf("notification service not initialized")
	}
	return c.NotificationService.MarkNotificationsRead(WithMetadata(ctx), &v1.MarkNotificationsReadRequest{Ids: ids, All: all})
}

func (c *Client) GetWorkspaceInvitation(ctx context.Context, id string) (*v1.GetWorkspaceInvitationResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.GetWorkspaceInvitation(WithMetadata(ctx), &v1.GetWorkspaceInvitationRequest{InvitationId: id})
}

func (c *Client) AcceptWorkspaceInvitationByID(ctx context.Context, id string) (*v1.AcceptWorkspaceInvitationResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.AcceptWorkspaceInvitationById(WithMetadata(ctx), &v1.AcceptWorkspaceInvitationByIdRequest{InvitationId: id})
}

func (c *Client) DeclineWorkspaceInvitation(ctx context.Context, id string) (*v1.DeclineWorkspaceInvitationResponse, error) {
	if c.WorkspaceService == nil {
		return nil, fmt.Errorf("workspace service not initialized")
	}
	return c.WorkspaceService.DeclineWorkspaceInvitation(WithMetadata(ctx), &v1.DeclineWorkspaceInvitationRequest{InvitationId: id})
}

func (c *Client) RequestSecurityRecovery(ctx context.Context, email string) (*v1.RequestSecurityRecoveryResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.RequestSecurityRecovery(WithMetadata(ctx), &v1.RequestSecurityRecoveryRequest{Email: email})
}

func (c *Client) GetSecurityRecovery(ctx context.Context, token string) (*v1.GetSecurityRecoveryResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.GetSecurityRecovery(WithMetadata(ctx), &v1.GetSecurityRecoveryRequest{Token: token})
}

func (c *Client) CancelSecurityRecovery(ctx context.Context, token string) (*v1.CancelSecurityRecoveryResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.CancelSecurityRecovery(WithMetadata(ctx), &v1.CancelSecurityRecoveryRequest{Token: token})
}

func (c *Client) CompleteSecurityRecovery(ctx context.Context, token, password string) (*v1.CompleteSecurityRecoveryResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.CompleteSecurityRecovery(WithMetadata(ctx), &v1.CompleteSecurityRecoveryRequest{Token: token, Password: password})
}

func (c *Client) CancelMySecurityRecovery(ctx context.Context) (*v1.CancelMySecurityRecoveryResponse, error) {
	if c.AuthService == nil {
		return nil, fmt.Errorf("auth service not initialized")
	}
	return c.AuthService.CancelMySecurityRecovery(WithMetadata(ctx), &v1.CancelMySecurityRecoveryRequest{})
}
