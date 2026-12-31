package agrpc_test

import (
	"context"
	"fmt"
	"testing"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type MockPingServiceClient struct {
	mock.Mock
}

func (m *MockPingServiceClient) Ping(ctx context.Context, in *v1.PingRequest, opts ...grpc.CallOption) (*v1.PingResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*v1.PingResponse), args.Error(1)
}

type MockScanServiceClient struct {
	mock.Mock
}

func (m *MockScanServiceClient) StartScan(ctx context.Context, in *v1.StartScanRequest, opts ...grpc.CallOption) (*v1.StartScanResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*v1.StartScanResponse), args.Error(1)
}

func (m *MockScanServiceClient) GetScanStatus(ctx context.Context, in *v1.GetScanStatusRequest, opts ...grpc.CallOption) (*v1.GetScanStatusResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*v1.GetScanStatusResponse), args.Error(1)
}

func (m *MockScanServiceClient) GetScanReport(ctx context.Context, in *v1.GetScanReportRequest, opts ...grpc.CallOption) (*v1.GetScanReportResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*v1.GetScanReportResponse), args.Error(1)
}

func (m *MockScanServiceClient) ListScans(ctx context.Context, in *v1.ListScansRequest, opts ...grpc.CallOption) (*v1.ListScansResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*v1.ListScansResponse), args.Error(1)
}

func (m *MockScanServiceClient) WatchScanStatus(ctx context.Context, in *v1.WatchScanStatusRequest, opts ...grpc.CallOption) (v1.ScanService_WatchScanStatusClient, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(v1.ScanService_WatchScanStatusClient), args.Error(1)
}

func (m *MockScanServiceClient) UpdateScanStatus(ctx context.Context, in *v1.UpdateScanStatusRequest, opts ...grpc.CallOption) (*v1.UpdateScanStatusResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.UpdateScanStatusResponse), args.Error(1)
}

type MockAgentServiceClient struct {
	mock.Mock
}

func (m *MockAgentServiceClient) RegisterAgent(ctx context.Context, in *v1.RegisterAgentRequest, opts ...grpc.CallOption) (*v1.RegisterAgentResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RegisterAgentResponse), args.Error(1)
}

func (m *MockAgentServiceClient) UpdateAgentStatus(ctx context.Context, in *v1.UpdateAgentStatusRequest, opts ...grpc.CallOption) (*v1.UpdateAgentStatusResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.UpdateAgentStatusResponse), args.Error(1)
}

func (m *MockAgentServiceClient) GetUploadLink(ctx context.Context, in *v1.GetUploadLinkRequest, opts ...grpc.CallOption) (*v1.GetUploadLinkResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.GetUploadLinkResponse), args.Error(1)
}

func (m *MockAgentServiceClient) VerifyAgentSecret(ctx context.Context, in *v1.VerifyAgentSecretRequest, opts ...grpc.CallOption) (*v1.VerifyAgentSecretResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.VerifyAgentSecretResponse), args.Error(1)
}

func (m *MockAgentServiceClient) ListAgents(ctx context.Context, in *v1.ListAgentsRequest, opts ...grpc.CallOption) (*v1.ListAgentsResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListAgentsResponse), args.Error(1)
}

func (m *MockAgentServiceClient) GetAgentStatusSummary(ctx context.Context, in *v1.GetAgentStatusSummaryRequest, opts ...grpc.CallOption) (*v1.GetAgentStatusSummaryResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.GetAgentStatusSummaryResponse), args.Error(1)
}

type MockVulnerabilityServiceClient struct {
	mock.Mock
}

func (m *MockVulnerabilityServiceClient) GetVulnerabilities(ctx context.Context, in *v1.GetVulnerabilitiesRequest, opts ...grpc.CallOption) (*v1.GetVulnerabilitiesResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*v1.GetVulnerabilitiesResponse), args.Error(1)
}

func (m *MockVulnerabilityServiceClient) GetEvidences(ctx context.Context, in *v1.GetEvidencesRequest, opts ...grpc.CallOption) (*v1.GetEvidencesResponse, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*v1.GetEvidencesResponse), args.Error(1)
}

type MockAuthServiceClient struct {
	v1.AuthServiceClient
	mock.Mock
}

func (m *MockAuthServiceClient) Login(ctx context.Context, in *v1.LoginRequest, opts ...grpc.CallOption) (*v1.LoginResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.LoginResponse), args.Error(1)
}

func (m *MockAuthServiceClient) Refresh(ctx context.Context, in *v1.RefreshRequest, opts ...grpc.CallOption) (*v1.RefreshResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RefreshResponse), args.Error(1)
}

func (m *MockAuthServiceClient) Logout(ctx context.Context, in *v1.LogoutRequest, opts ...grpc.CallOption) (*v1.LogoutResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.LogoutResponse), args.Error(1)
}

func (m *MockAuthServiceClient) SetupPassword(ctx context.Context, in *v1.SetupPasswordRequest, opts ...grpc.CallOption) (*v1.SetupPasswordResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.SetupPasswordResponse), args.Error(1)
}

func (m *MockAuthServiceClient) GetMe(ctx context.Context, in *v1.GetMeRequest, opts ...grpc.CallOption) (*v1.GetMeResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.GetMeResponse), args.Error(1)
}

func (m *MockAuthServiceClient) UpdateProfile(ctx context.Context, in *v1.UpdateProfileRequest, opts ...grpc.CallOption) (*v1.UpdateProfileResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.UpdateProfileResponse), args.Error(1)
}

func (m *MockAuthServiceClient) UpdateEmail(ctx context.Context, in *v1.UpdateEmailRequest, opts ...grpc.CallOption) (*v1.UpdateEmailResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.UpdateEmailResponse), args.Error(1)
}

func (m *MockAuthServiceClient) UpdatePassword(ctx context.Context, in *v1.UpdatePasswordRequest, opts ...grpc.CallOption) (*v1.UpdatePasswordResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.UpdatePasswordResponse), args.Error(1)
}

func (m *MockAuthServiceClient) RemoveAvatar(ctx context.Context, in *v1.RemoveAvatarRequest, opts ...grpc.CallOption) (*v1.RemoveAvatarResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RemoveAvatarResponse), args.Error(1)
}

func (m *MockAuthServiceClient) StartTotpEnrollment(ctx context.Context, in *v1.StartTotpEnrollmentRequest, opts ...grpc.CallOption) (*v1.StartTotpEnrollmentResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.StartTotpEnrollmentResponse), args.Error(1)
}

func (m *MockAuthServiceClient) ConfirmTotpEnrollment(ctx context.Context, in *v1.ConfirmTotpEnrollmentRequest, opts ...grpc.CallOption) (*v1.ConfirmTotpEnrollmentResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ConfirmTotpEnrollmentResponse), args.Error(1)
}

func (m *MockAuthServiceClient) DisableTotp(ctx context.Context, in *v1.DisableTotpRequest, opts ...grpc.CallOption) (*v1.DisableTotpResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.DisableTotpResponse), args.Error(1)
}

func (m *MockAuthServiceClient) RegenerateRecoveryCodes(ctx context.Context, in *v1.RegenerateRecoveryCodesRequest, opts ...grpc.CallOption) (*v1.RegenerateRecoveryCodesResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RegenerateRecoveryCodesResponse), args.Error(1)
}

func (m *MockAuthServiceClient) StartPasskeyRegistration(ctx context.Context, in *v1.StartPasskeyRegistrationRequest, opts ...grpc.CallOption) (*v1.StartPasskeyRegistrationResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.StartPasskeyRegistrationResponse), args.Error(1)
}

func (m *MockAuthServiceClient) FinishPasskeyRegistration(ctx context.Context, in *v1.FinishPasskeyRegistrationRequest, opts ...grpc.CallOption) (*v1.FinishPasskeyRegistrationResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.FinishPasskeyRegistrationResponse), args.Error(1)
}

func (m *MockAuthServiceClient) ListPasskeys(ctx context.Context, in *v1.ListPasskeysRequest, opts ...grpc.CallOption) (*v1.ListPasskeysResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListPasskeysResponse), args.Error(1)
}

func (m *MockAuthServiceClient) DeletePasskey(ctx context.Context, in *v1.DeletePasskeyRequest, opts ...grpc.CallOption) (*v1.DeletePasskeyResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.DeletePasskeyResponse), args.Error(1)
}

func (m *MockAuthServiceClient) StartPasskeyLogin(ctx context.Context, in *v1.StartPasskeyLoginRequest, opts ...grpc.CallOption) (*v1.StartPasskeyLoginResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.StartPasskeyLoginResponse), args.Error(1)
}

func (m *MockAuthServiceClient) FinishPasskeyLogin(ctx context.Context, in *v1.FinishPasskeyLoginRequest, opts ...grpc.CallOption) (*v1.FinishPasskeyLoginResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.FinishPasskeyLoginResponse), args.Error(1)
}

func (m *MockAuthServiceClient) VerifyTotpLogin(ctx context.Context, in *v1.VerifyTotpLoginRequest, opts ...grpc.CallOption) (*v1.VerifyTotpLoginResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.VerifyTotpLoginResponse), args.Error(1)
}

type MockBillingServiceClient struct {
	mock.Mock
}

func (m *MockBillingServiceClient) GetBalance(ctx context.Context, in *v1.GetBalanceRequest, opts ...grpc.CallOption) (*v1.GetBalanceResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.GetBalanceResponse), args.Error(1)
}

func (m *MockBillingServiceClient) AdjustTokens(ctx context.Context, in *v1.AdjustTokensRequest, opts ...grpc.CallOption) (*v1.AdjustTokensResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.AdjustTokensResponse), args.Error(1)
}

func (m *MockBillingServiceClient) PreFlightCheck(ctx context.Context, in *v1.PreFlightCheckRequest, opts ...grpc.CallOption) (*v1.PreFlightCheckResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.PreFlightCheckResponse), args.Error(1)
}

func (m *MockBillingServiceClient) GetLedger(ctx context.Context, in *v1.GetLedgerRequest, opts ...grpc.CallOption) (*v1.GetLedgerResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.GetLedgerResponse), args.Error(1)
}

func (m *MockBillingServiceClient) GetUsageStats(ctx context.Context, in *v1.GetUsageStatsRequest, opts ...grpc.CallOption) (*v1.GetUsageStatsResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.GetUsageStatsResponse), args.Error(1)
}

type MockWorkspaceServiceClient struct {
	v1.WorkspaceServiceClient
	mock.Mock
}

func (m *MockWorkspaceServiceClient) CreateCompany(ctx context.Context, in *v1.CreateCompanyRequest, opts ...grpc.CallOption) (*v1.CreateCompanyResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.CreateCompanyResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) ListCompanies(ctx context.Context, in *v1.ListCompaniesRequest, opts ...grpc.CallOption) (*v1.ListCompaniesResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListCompaniesResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) OnboardCompany(ctx context.Context, in *v1.OnboardCompanyRequest, opts ...grpc.CallOption) (*v1.OnboardCompanyResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.OnboardCompanyResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) RotateAgentToken(ctx context.Context, in *v1.RotateAgentTokenRequest, opts ...grpc.CallOption) (*v1.RotateAgentTokenResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RotateAgentTokenResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) RevokeAgentToken(ctx context.Context, in *v1.RevokeAgentTokenRequest, opts ...grpc.CallOption) (*v1.RevokeAgentTokenResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RevokeAgentTokenResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) WatchCompanyUpdates(ctx context.Context, in *v1.WatchCompanyUpdatesRequest, opts ...grpc.CallOption) (v1.WorkspaceService_WatchCompanyUpdatesClient, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(v1.WorkspaceService_WatchCompanyUpdatesClient), args.Error(1)
}

func (m *MockWorkspaceServiceClient) ListAuditLogs(ctx context.Context, in *v1.ListAuditLogsRequest, opts ...grpc.CallOption) (*v1.ListAuditLogsResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListAuditLogsResponse), args.Error(1)
}

func TestClient_Ping(t *testing.T) {
	mockPing := new(MockPingServiceClient)
	client := &agrpc.Client{
		PingService: mockPing,
	}

	mockPing.On("Ping", mock.Anything, mock.Anything).Return(&v1.PingResponse{Message: "pong"}, nil)

	msg, err := client.Ping(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "pong", msg)
}

func TestClient_ScanServices(t *testing.T) {
	mockScan := new(MockScanServiceClient)
	mockVuln := new(MockVulnerabilityServiceClient)
	client := &agrpc.Client{
		ScanService:          mockScan,
		VulnerabilityService: mockVuln,
	}

	mockScan.On("StartScan", mock.Anything, mock.Anything).Return(&v1.StartScanResponse{ScanId: "s1"}, nil)
	mockScan.On("GetScanStatus", mock.Anything, mock.Anything).Return(&v1.GetScanStatusResponse{Status: "RUNNING"}, nil)
	mockVuln.On("GetVulnerabilities", mock.Anything, mock.Anything).Return(&v1.GetVulnerabilitiesResponse{Vulnerabilities: []*v1.Vulnerability{}}, nil)

	resp, err := client.StartScan(context.Background(), "img", nil)
	assert.NoError(t, err)
	assert.Equal(t, "s1", resp.ScanId)

	statusResp, err := client.GetScanStatus(context.Background(), "s1")
	assert.NoError(t, err)
	assert.Equal(t, "RUNNING", statusResp.Status)

	vulns, err := client.GetVulnerabilities(context.Background(), "s1")
	assert.NoError(t, err)
	assert.Len(t, vulns, 0)

	mockScan.On("GetScanReport", mock.Anything, mock.Anything).Return(&v1.GetScanReportResponse{PdfData: []byte("pdf")}, nil)
	report, err := client.GetScanReport(context.Background(), "s1")
	assert.NoError(t, err)
	assert.Equal(t, []byte("pdf"), report)

	mockScan.On("ListScans", mock.Anything, mock.Anything).Return(&v1.ListScansResponse{Scans: []*v1.ScanDetails{}}, nil)
	scans, err := client.ListScans(context.Background())
	assert.NoError(t, err)
	assert.Len(t, scans, 0)

	mockVuln.On("GetEvidences", mock.Anything, mock.Anything).Return(&v1.GetEvidencesResponse{Evidences: []*v1.Evidence{}}, nil)
	evidences, err := client.GetEvidences(context.Background(), "v1")
	assert.NoError(t, err)
	assert.Len(t, evidences, 0)
}

func TestClient_Failures(t *testing.T) {
	mockScan := new(MockScanServiceClient)
	mockVuln := new(MockVulnerabilityServiceClient)
	client := &agrpc.Client{
		ScanService:          mockScan,
		VulnerabilityService: mockVuln,
	}

	mockScan.On("StartScan", mock.Anything, mock.Anything).Return((*v1.StartScanResponse)(nil), fmt.Errorf("rpc error"))
	mockScan.On("GetScanStatus", mock.Anything, mock.Anything).Return((*v1.GetScanStatusResponse)(nil), fmt.Errorf("rpc error"))
	mockVuln.On("GetVulnerabilities", mock.Anything, mock.Anything).Return((*v1.GetVulnerabilitiesResponse)(nil), fmt.Errorf("rpc error"))

	mockScan.On("GetVulnerabilities", mock.Anything, mock.Anything).Return((*v1.GetVulnerabilitiesResponse)(nil), fmt.Errorf("rpc error")) // Unused maybe
	mockScan.On("GetScanReport", mock.Anything, mock.Anything).Return((*v1.GetScanReportResponse)(nil), fmt.Errorf("rpc error"))
	mockScan.On("ListScans", mock.Anything, mock.Anything).Return((*v1.ListScansResponse)(nil), fmt.Errorf("rpc error"))
	mockVuln.On("GetEvidences", mock.Anything, mock.Anything).Return((*v1.GetEvidencesResponse)(nil), fmt.Errorf("rpc error"))

	mockAuth := new(MockAuthServiceClient)
	client.AuthService = mockAuth
	mockAuth.On("Login", mock.Anything, mock.Anything).Return((*v1.LoginResponse)(nil), fmt.Errorf("rpc error"))
	mockAuth.On("Refresh", mock.Anything, mock.Anything).Return((*v1.RefreshResponse)(nil), fmt.Errorf("rpc error"))
	mockAuth.On("Logout", mock.Anything, mock.Anything).Return((*v1.LogoutResponse)(nil), fmt.Errorf("rpc error"))

	_, err := client.StartScan(context.Background(), "img", nil)
	assert.Error(t, err)

	_, err = client.GetScanStatus(context.Background(), "s1")
	assert.Error(t, err)

	_, err = client.GetVulnerabilities(context.Background(), "s1")
	assert.Error(t, err)

	_, err = client.GetScanReport(context.Background(), "s1")
	assert.Error(t, err)

	_, err = client.ListScans(context.Background())
	assert.Error(t, err)

	_, err = client.GetEvidences(context.Background(), "v1")
	assert.Error(t, err)

	_, err = client.Login(context.Background(), "e", "p", "1.2.3.4", "ua", "")
	assert.Error(t, err)

	_, err = client.Refresh(context.Background(), "r")
	assert.Error(t, err)

	_, err = client.Logout(context.Background(), "r")
	assert.Error(t, err)
}

func TestClient_AuthMethods(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	client := &agrpc.Client{
		AuthService: mockAuth,
	}

	ctx := context.Background()

	// Login
	mockAuth.On("Login", mock.Anything, &v1.LoginRequest{Email: "e", Password: "p"}).
		Return(&v1.LoginResponse{AccessToken: "a", RefreshToken: "r"}, nil)
	resp, err := client.Login(ctx, "e", "p", "1.2.3.4", "ua", "")
	assert.NoError(t, err)
	assert.Equal(t, "a", resp.AccessToken)

	// Refresh
	mockAuth.On("Refresh", ctx, &v1.RefreshRequest{RefreshToken: "r"}).
		Return(&v1.RefreshResponse{AccessToken: "a2"}, nil)
	respR, err := client.Refresh(ctx, "r")
	assert.NoError(t, err)
	assert.Equal(t, "a2", respR.AccessToken)

	// Logout
	mockAuth.On("Logout", ctx, &v1.LogoutRequest{RefreshToken: "r"}).
		Return(&v1.LogoutResponse{Success: true}, nil)
	respL, err := client.Logout(ctx, "r")
	assert.NoError(t, err)
	assert.True(t, respL.Success)

	// SetupPassword
	mockAuth.On("SetupPassword", mock.Anything, &v1.SetupPasswordRequest{InvitationToken: "i", NewPassword: "n"}).
		Return(&v1.SetupPasswordResponse{AccessToken: "a3", RefreshToken: "r3", AgentToken: "ag_once"}, nil)
	respS, err := client.SetupPassword(ctx, "i", "n", "1.2.3.4", "ua")
	assert.NoError(t, err)
	assert.Equal(t, "a3", respS.AccessToken)
	assert.Equal(t, "ag_once", respS.AgentToken)

	// StartTotpEnrollment
	mockAuth.On("StartTotpEnrollment", ctx, &v1.StartTotpEnrollmentRequest{}).
		Return(&v1.StartTotpEnrollmentResponse{Secret: "sec", OtpauthUri: "otpauth://totp/..."}, nil)
	respStart, err := client.StartTotpEnrollment(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "sec", respStart.Secret)
	assert.Equal(t, "otpauth://totp/...", respStart.OtpauthUri)

	// ConfirmTotpEnrollment
	mockAuth.On("ConfirmTotpEnrollment", ctx, &v1.ConfirmTotpEnrollmentRequest{Code: "123456"}).
		Return(&v1.ConfirmTotpEnrollmentResponse{Success: true}, nil)
	respConfirm, err := client.ConfirmTotpEnrollment(ctx, "123456")
	assert.NoError(t, err)
	assert.True(t, respConfirm.Success)

	// DisableTotp
	mockAuth.On("DisableTotp", ctx, &v1.DisableTotpRequest{Password: "p", Code: "123456"}).
		Return(&v1.DisableTotpResponse{Success: true}, nil)
	respDisable, err := client.DisableTotp(ctx, "p", "123456")
	assert.NoError(t, err)
	assert.True(t, respDisable.Success)

	// RegenerateRecoveryCodes
	mockAuth.On("RegenerateRecoveryCodes", ctx, &v1.RegenerateRecoveryCodesRequest{Password: "p", Code: "123456"}).
		Return(&v1.RegenerateRecoveryCodesResponse{RecoveryCodes: []string{"AAAAA-BBBBB"}}, nil)
	respRegen, err := client.RegenerateRecoveryCodes(ctx, "p", "123456")
	assert.NoError(t, err)
	assert.Equal(t, []string{"AAAAA-BBBBB"}, respRegen.RecoveryCodes)

	// VerifyTotpLogin
	mockAuth.On("VerifyTotpLogin", mock.Anything, &v1.VerifyTotpLoginRequest{MfaToken: "mfa", Code: "123456"}).
		Return(&v1.VerifyTotpLoginResponse{AccessToken: "a4", RefreshToken: "r4"}, nil)
	respVerify, err := client.VerifyTotpLogin(ctx, "mfa", "123456", "1.2.3.4", "ua", "")
	assert.NoError(t, err)
	assert.Equal(t, "a4", respVerify.AccessToken)
	assert.Equal(t, "r4", respVerify.RefreshToken)
}

func TestClient_NilServices(t *testing.T) {
	client := &agrpc.Client{}

	_, err := client.Ping(context.Background())
	assert.Error(t, err)

	_, err = client.StartScan(context.Background(), "img", nil)
	assert.Error(t, err)

	_, err = client.GetScanStatus(context.Background(), "s1")
	assert.Error(t, err)

	_, err = client.ListScans(context.Background())
	assert.Error(t, err)

	_, err = client.GetScanReport(context.Background(), "s1")
	assert.Error(t, err)

	_, err = client.GetVulnerabilities(context.Background(), "s1")
	assert.Error(t, err)

	_, err = client.GetEvidences(context.Background(), "v1")
	assert.Error(t, err)

	_, err = client.WatchScanStatus(context.Background(), "s1")
	assert.Error(t, err)

	_, err = client.RegisterAgent(context.Background(), "t", "n")
	assert.Error(t, err)

	_, err = client.UpdateAgentStatus(context.Background(), "a", "s", "pk")
	assert.Error(t, err)

	_, err = client.SetupPassword(context.Background(), "i", "n", "1.2.3.4", "ua")
	assert.Error(t, err)

	_, err = client.GetUploadLink(context.Background(), "a", "f")
	assert.Error(t, err)

	_, err = client.StartTotpEnrollment(context.Background())
	assert.Error(t, err)

	_, err = client.ConfirmTotpEnrollment(context.Background(), "123456")
	assert.Error(t, err)

	_, err = client.DisableTotp(context.Background(), "p", "123456")
	assert.Error(t, err)

	_, err = client.RegenerateRecoveryCodes(context.Background(), "p", "123456")
	assert.Error(t, err)

	_, err = client.VerifyTotpLogin(context.Background(), "mfa", "123456", "1.2.3.4", "ua", "")
	assert.Error(t, err)
}

func TestClient_UpdateMethods(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	client := &agrpc.Client{
		AuthService: mockAuth,
	}

	ctx := context.Background()

	// UpdateProfile
	mockAuth.On("UpdateProfile", ctx, &v1.UpdateProfileRequest{Name: "New", AvatarUrl: ""}).
		Return(&v1.UpdateProfileResponse{Success: true}, nil)
	respP, err := client.UpdateProfile(ctx, "New", "")
	assert.NoError(t, err)
	assert.True(t, respP.Success)

	// UpdateEmail
	mockAuth.On("UpdateEmail", ctx, &v1.UpdateEmailRequest{NewEmail: "new@e.com"}).
		Return(&v1.UpdateEmailResponse{Success: true}, nil)
	respE, err := client.UpdateEmail(ctx, "new@e.com")
	assert.NoError(t, err)
	assert.True(t, respE.Success)

	// UpdatePassword
	mockAuth.On("UpdatePassword", ctx, &v1.UpdatePasswordRequest{OldPassword: "o", NewPassword: "n"}).
		Return(&v1.UpdatePasswordResponse{Success: true}, nil)
	respW, err := client.UpdatePassword(ctx, "o", "n")
	assert.NoError(t, err)
	assert.True(t, respW.Success)
}

func TestClient_CompanyMethods(t *testing.T) {
	mockCompany := new(MockWorkspaceServiceClient)
	client := &agrpc.Client{
		WorkspaceService: mockCompany,
	}

	ctx := context.Background()

	// CreateCompany
	mockCompany.On("CreateCompany", ctx, &v1.CreateCompanyRequest{Name: "C", OwnerEmail: "e"}).
		Return(&v1.CreateCompanyResponse{Id: "id", Name: "C"}, nil)
	respC, err := client.CreateCompany(ctx, "C", "e")
	assert.NoError(t, err)
	assert.Equal(t, "id", respC.Id)

	// ListCompanies
	mockCompany.On("ListCompanies", ctx, &v1.ListCompaniesRequest{}).
		Return(&v1.ListCompaniesResponse{Companies: []*v1.CompanySummary{}}, nil)
	respL, err := client.ListCompanies(ctx)
	assert.NoError(t, err)
	assert.Len(t, respL, 0)

	// RotateAgentToken
	mockCompany.On("RotateAgentToken", ctx, &v1.RotateAgentTokenRequest{WorkspaceId: "c1"}).
		Return(&v1.RotateAgentTokenResponse{AgentToken: "ag_rotated-token"}, nil)
	respR, err := client.RotateAgentToken(ctx, "c1")
	assert.NoError(t, err)
	assert.Equal(t, "ag_rotated-token", respR.AgentToken)

	// RevokeAgentToken
	mockCompany.On("RevokeAgentToken", ctx, &v1.RevokeAgentTokenRequest{WorkspaceId: "c1"}).
		Return(&v1.RevokeAgentTokenResponse{Success: true}, nil)
	respV, err := client.RevokeAgentToken(ctx, "c1")
	assert.NoError(t, err)
	assert.True(t, respV.Success)
}

func TestNewClient(t *testing.T) {
	_, err := agrpc.NewClient("localhost:1234", agrpc.TLSConfig{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mTLS is required")
}

func TestClient_GetMe(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	client := &agrpc.Client{
		AuthService: mockAuth,
	}

	ctx := context.Background()
	mockAuth.On("GetMe", mock.Anything, &v1.GetMeRequest{}).
		Return(&v1.GetMeResponse{Id: "u1"}, nil)

	resp, err := client.GetMe(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "u1", resp.Id)
}

func TestClient_TLSLoading_Error(t *testing.T) {
	// Provide invalid paths to trigger errors in loadTLSCredentials
	conf := agrpc.TLSConfig{
		Enable:   true,
		CAPath:   "nonexistent_ca",
		CertPath: "nonexistent_cert",
		KeyPath:  "nonexistent_key",
	}

	_, err := agrpc.NewClient("localhost:1234", conf)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load TLS credentials")
}
func TestClient_AdminMethods(t *testing.T) {
	mockCompany := new(MockWorkspaceServiceClient)
	client := &agrpc.Client{
		WorkspaceService: mockCompany,
	}

	ctx := context.Background()

	// SearchCompanies
	mockCompany.On("ListCompanies", mock.Anything, &v1.ListCompaniesRequest{}).
		Return(&v1.ListCompaniesResponse{
			Companies: []*v1.CompanySummary{
				{Id: "c1", Name: "Company 1"},
			},
		}, nil).Once()

	respS, err := client.SearchCompanies(ctx, "test")
	assert.NoError(t, err)
	assert.Len(t, respS, 1)
	assert.Equal(t, "c1", respS[0].Id)

	// SearchUsers
	mockCompany.On("ListCompanies", mock.Anything, &v1.ListCompaniesRequest{}).
		Return(&v1.ListCompaniesResponse{
			Companies: []*v1.CompanySummary{
				{Id: "u1", Name: "User 1"},
			},
		}, nil).Once()

	respU, err := client.SearchUsers(ctx, "test", "c1")
	assert.NoError(t, err)
	assert.Len(t, respU, 1)
	assert.Equal(t, "u1", respU[0].Id)

	// AdminCreateUser
	mockCompany.On("CreateCompany", mock.Anything, &v1.CreateCompanyRequest{
		Name:       "New User",
		OwnerEmail: "user@test.com",
	}).Return(&v1.CreateCompanyResponse{Id: "u2"}, nil)

	respC, err := client.AdminCreateUser(ctx, "New User", "user@test.com", "pass1234", "admin", "c1")
	assert.NoError(t, err)
	assert.Equal(t, "u2", respC.Id)

	mockCompany.On("CreateCompany", mock.Anything, &v1.CreateCompanyRequest{
		Name:       "Tenant User",
		OwnerEmail: "tenant@test.com",
	}).Return(&v1.CreateCompanyResponse{Id: "u3"}, nil)

	respT, err := client.InviteTenantUser(ctx, "Tenant User", "tenant@test.com", "viewer", "c1")
	assert.NoError(t, err)
	assert.Equal(t, "u3", respT.Id)

	mockCompany.On("CreateCompany", mock.Anything, &v1.CreateCompanyRequest{
		Name: "u3",
	}).Return(&v1.CreateCompanyResponse{Id: "u3"}, nil).Twice()

	respRole, err := client.UpdateTenantUserRole(ctx, "u3", "operateur", "c1")
	assert.NoError(t, err)
	assert.Equal(t, "u3", respRole.Id)

	respDeactivate, err := client.DeactivateTenantUser(ctx, "u3", "c1")
	assert.NoError(t, err)
	assert.Equal(t, "u3", respDeactivate.Id)
}

func TestClient_RemoveAvatar(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	client := &agrpc.Client{
		AuthService: mockAuth,
	}

	mockAuth.On("RemoveAvatar", mock.Anything, &v1.RemoveAvatarRequest{}).
		Return(&v1.RemoveAvatarResponse{Success: true}, nil)

	resp, err := client.RemoveAvatar(context.Background())
	assert.NoError(t, err)
	assert.True(t, resp.Success)
}

func TestClient_OnboardCompany(t *testing.T) {
	mockCompany := new(MockWorkspaceServiceClient)
	client := &agrpc.Client{
		WorkspaceService: mockCompany,
	}

	mockCompany.On("OnboardCompany", mock.Anything, &v1.OnboardCompanyRequest{
		CompanyName: "Co",
		OwnerName:   "Owner",
		OwnerEmail:  "e",
	}).Return(&v1.OnboardCompanyResponse{WorkspaceId: "c1"}, nil)

	resp, err := client.OnboardCompany(context.Background(), "Co", "Owner", "e")
	assert.NoError(t, err)
	assert.Equal(t, "c1", resp.WorkspaceId)
}

func TestClient_AdminMethods_Errors(t *testing.T) {
	mockCompany := new(MockWorkspaceServiceClient)
	client := &agrpc.Client{
		WorkspaceService: mockCompany,
	}
	ctx := context.Background()

	mockCompany.On("ListCompanies", mock.Anything, mock.Anything).Return((*v1.ListCompaniesResponse)(nil), fmt.Errorf("rpc error"))
	mockCompany.On("CreateCompany", mock.Anything, mock.Anything).Return((*v1.CreateCompanyResponse)(nil), fmt.Errorf("rpc error"))
	mockCompany.On("OnboardCompany", mock.Anything, mock.Anything).Return((*v1.OnboardCompanyResponse)(nil), fmt.Errorf("rpc error"))
	mockCompany.On("RotateAgentToken", mock.Anything, mock.Anything).Return((*v1.RotateAgentTokenResponse)(nil), fmt.Errorf("rpc error"))
	mockCompany.On("RevokeAgentToken", mock.Anything, mock.Anything).Return((*v1.RevokeAgentTokenResponse)(nil), fmt.Errorf("rpc error"))

	_, err := client.SearchCompanies(ctx, "q")
	assert.Error(t, err)

	_, err = client.SearchUsers(ctx, "q", "c1")
	assert.Error(t, err)

	_, err = client.AdminCreateUser(ctx, "n", "e", "p", "r", "c1")
	assert.Error(t, err)

	_, err = client.InviteTenantUser(ctx, "n", "e", "r", "c1")
	assert.Error(t, err)

	_, err = client.UpdateTenantUserRole(ctx, "u", "r", "c1")
	assert.Error(t, err)

	_, err = client.DeactivateTenantUser(ctx, "u", "c1")
	assert.Error(t, err)

	_, err = client.OnboardCompany(ctx, "c", "n", "e")
	assert.Error(t, err)

	_, err = client.RotateAgentToken(ctx, "c1")
	assert.Error(t, err)

	_, err = client.RevokeAgentToken(ctx, "c1")
	assert.Error(t, err)

	// Nil service error cases
	client.WorkspaceService = nil
	_, err = client.SearchCompanies(ctx, "q")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.SearchUsers(ctx, "q", "c1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.AdminCreateUser(ctx, "n", "e", "p", "r", "c1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.InviteTenantUser(ctx, "n", "e", "r", "c1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.UpdateTenantUserRole(ctx, "u", "r", "c1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.DeactivateTenantUser(ctx, "u", "c1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.OnboardCompany(ctx, "c", "n", "e")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.RotateAgentToken(ctx, "c1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.RevokeAgentToken(ctx, "c1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	client.BillingService = nil
	_, err = client.GetBalance(ctx, "c1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.GetLedger(ctx, "c1", 10, 0)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	_, err = client.GetUsageStats(ctx, "c1", 30)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	client.AuthService = nil
	_, err = client.RemoveAvatar(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")
}

func TestClient_BillingMethods(t *testing.T) {
	mockBilling := new(MockBillingServiceClient)
	client := &agrpc.Client{
		BillingService: mockBilling,
	}
	ctx := context.Background()

	// GetBalance
	mockBilling.On("GetBalance", mock.Anything, &v1.GetBalanceRequest{WorkspaceId: "c1"}).
		Return(&v1.GetBalanceResponse{Balance: 100}, nil)
	balance, err := client.GetBalance(ctx, "c1")
	assert.NoError(t, err)
	assert.Equal(t, int64(100), balance.Balance)

	// GetLedger
	mockBilling.On("GetLedger", mock.Anything, &v1.GetLedgerRequest{WorkspaceId: "c1", Limit: 10, Offset: 0}).
		Return(&v1.GetLedgerResponse{Entries: []*v1.LedgerEntry{}}, nil)
	ledger, err := client.GetLedger(ctx, "c1", 10, 0)
	assert.NoError(t, err)
	assert.Len(t, ledger.Entries, 0)

	// GetUsageStats
	mockBilling.On("GetUsageStats", mock.Anything, &v1.GetUsageStatsRequest{WorkspaceId: "c1", Days: 30}).
		Return(&v1.GetUsageStatsResponse{Days: []*v1.UsageDay{}}, nil)
	stats, err := client.GetUsageStats(ctx, "c1", 30)
	assert.NoError(t, err)
	assert.Len(t, stats.Days, 0)

	// PreFlightCheck
	mockBilling.On("PreFlightCheck", mock.Anything, mock.Anything).
		Return(&v1.PreFlightCheckResponse{SufficientBalance: true}, nil)
	allowed, err := client.PreFlightCheck(ctx, "c1", 1, 0, 0)
	assert.NoError(t, err)
	assert.True(t, allowed.SufficientBalance)
}

func TestWithMetadata(t *testing.T) {
	ctx := context.Background()
	// Test empty context
	newCtx := agrpc.WithMetadata(ctx)
	assert.Equal(t, ctx, newCtx)

	// Test full context
	ctx = context.WithValue(ctx, types.UserIDKey, "u1")
	ctx = context.WithValue(ctx, types.WorkspaceIDKey, "c1")
	ctx = context.WithValue(ctx, types.RoleKey, "admin")
	ctx = context.WithValue(ctx, types.TokenKey, "secret_token")

	newCtx = agrpc.WithMetadata(ctx)
	assert.NotEqual(t, ctx, newCtx)

	md, ok := metadata.FromOutgoingContext(newCtx)
	assert.True(t, ok)
	assert.Equal(t, []string{"u1"}, md.Get("user-id"))
	assert.Equal(t, []string{"c1"}, md.Get("workspace-id"))
	assert.Equal(t, []string{"admin"}, md.Get("role"))
	assert.Equal(t, []string{"Bearer secret_token"}, md.Get("authorization"))
}

func TestClient_VerifyAgentSecret(t *testing.T) {
	mockAgent := new(MockAgentServiceClient)
	client := &agrpc.Client{
		AgentService: mockAgent,
	}

	ctx := context.Background()
	mockAgent.On("VerifyAgentSecret", ctx, &v1.VerifyAgentSecretRequest{AgentId: "a1", Secret: "s1"}).
		Return(&v1.VerifyAgentSecretResponse{Valid: true, TenantId: "t1"}, nil)

	resp, err := client.VerifyAgentSecret(ctx, "a1", "s1")
	assert.NoError(t, err)
	assert.True(t, resp.Valid)
	assert.Equal(t, "t1", resp.TenantId)
}

func TestClient_VerifyToken(t *testing.T) {
	mockAuth := new(MockInternalAuthServiceClient) // I need to check if this exists
	client := &agrpc.Client{
		InternalAuthService: mockAuth,
	}

	ctx := context.Background()
	mockAuth.On("VerifyToken", ctx, &v1.VerifyTokenRequest{Token: "t1"}).
		Return(&v1.VerifyTokenResponse{Valid: true, TenantId: "tenant1"}, nil)

	resp, err := client.VerifyToken(ctx, "t1")
	assert.NoError(t, err)
	assert.True(t, resp.Valid)
	assert.Equal(t, "tenant1", resp.TenantId)
}

func TestClient_AgentMethods(t *testing.T) {
	mockAgent := new(MockAgentServiceClient)
	client := &agrpc.Client{
		AgentService: mockAgent,
	}

	ctx := context.Background()

	// RegisterAgent
	mockAgent.On("RegisterAgent", ctx, &v1.RegisterAgentRequest{Token: "t1", Name: "n1"}).
		Return(&v1.RegisterAgentResponse{AgentId: "a1"}, nil)
	respR, err := client.RegisterAgent(ctx, "t1", "n1")
	assert.NoError(t, err)
	assert.Equal(t, "a1", respR.AgentId)

	// UpdateAgentStatus
	mockAgent.On("UpdateAgentStatus", ctx, &v1.UpdateAgentStatusRequest{AgentId: "a1", Status: "IDLE", PayloadKey: "pk1"}).
		Return(&v1.UpdateAgentStatusResponse{Success: true}, nil)
	respU, err := client.UpdateAgentStatus(ctx, "a1", "IDLE", "pk1")
	assert.NoError(t, err)
	assert.True(t, respU.Success)

	// GetUploadLink
	mockAgent.On("GetUploadLink", ctx, &v1.GetUploadLinkRequest{AgentId: "a1", Filename: "f1"}).
		Return(&v1.GetUploadLinkResponse{Url: "http://minio/f1"}, nil)
	respG, err := client.GetUploadLink(ctx, "a1", "f1")
	assert.NoError(t, err)
	assert.Equal(t, "http://minio/f1", respG.Url)

	// ListAgents
	mockAgent.On("ListAgents", mock.Anything, &v1.ListAgentsRequest{WorkspaceId: "c1"}).
		Return(&v1.ListAgentsResponse{Agents: []*v1.AgentRecord{{Id: "a1"}}}, nil)
	respL, err := client.ListAgents(ctx, "c1")
	assert.NoError(t, err)
	assert.Len(t, respL.Agents, 1)

	// GetAgentStatusSummary
	mockAgent.On("GetAgentStatusSummary", mock.Anything, &v1.GetAgentStatusSummaryRequest{WorkspaceId: "c1"}).
		Return(&v1.GetAgentStatusSummaryResponse{TotalAgents: 1, ActiveAgents: 1}, nil)
	respS, err := client.GetAgentStatusSummary(ctx, "c1")
	assert.NoError(t, err)
	assert.Equal(t, int32(1), respS.TotalAgents)
}

type MockInternalAuthServiceClient struct {
	mock.Mock
}

func (m *MockInternalAuthServiceClient) VerifyToken(ctx context.Context, in *v1.VerifyTokenRequest, opts ...grpc.CallOption) (*v1.VerifyTokenResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.VerifyTokenResponse), args.Error(1)
}

func TestClient_SearchMethods(t *testing.T) {
	mockCompany := new(MockWorkspaceServiceClient)
	client := &agrpc.Client{WorkspaceService: mockCompany}
	ctx := context.Background()

	mockCompany.On("ListCompanies", mock.Anything, mock.Anything).Return(&v1.ListCompaniesResponse{}, nil)
	_, err := client.SearchCompanies(ctx, "q")
	assert.NoError(t, err)

	_, err = client.SearchUsers(ctx, "q", "c1")
	assert.NoError(t, err)
}

func TestClient_BillingPreFlight(t *testing.T) {
	mockBilling := new(MockBillingServiceClient)
	client := &agrpc.Client{BillingService: mockBilling}
	ctx := context.Background()

	mockBilling.On("PreFlightCheck", mock.Anything, mock.Anything).Return(&v1.PreFlightCheckResponse{}, nil)
	_, err := client.PreFlightCheck(ctx, "c1", 1, 1, 1)
	assert.NoError(t, err)
}

func TestClient_AdjustTokens(t *testing.T) {
	mockBilling := new(MockBillingServiceClient)
	client := &agrpc.Client{BillingService: mockBilling}
	ctx := context.Background()

	mockBilling.On("AdjustTokens", mock.Anything, mock.Anything).Return(&v1.AdjustTokensResponse{}, nil)
	_, err := client.AdjustTokens(ctx, "c1", 100, "reason")
	assert.NoError(t, err)
}

func TestClient_RemainingMethods(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	mockBilling := new(MockBillingServiceClient)
	client := &agrpc.Client{
		AuthService:    mockAuth,
		BillingService: mockBilling,
	}
	ctx := context.Background()

	mockAuth.On("GetMe", mock.Anything, mock.Anything).Return(&v1.GetMeResponse{}, nil)
	_, _ = client.GetMe(ctx)

	mockAuth.On("UpdateProfile", mock.Anything, mock.Anything).Return(&v1.UpdateProfileResponse{}, nil)
	_, _ = client.UpdateProfile(ctx, "n", "a")

	mockAuth.On("UpdateEmail", mock.Anything, mock.Anything).Return(&v1.UpdateEmailResponse{}, nil)
	_, _ = client.UpdateEmail(ctx, "e")

	mockAuth.On("UpdatePassword", mock.Anything, mock.Anything).Return(&v1.UpdatePasswordResponse{}, nil)
	_, _ = client.UpdatePassword(ctx, "o", "n")

	mockBilling.On("GetUsageStats", mock.Anything, mock.Anything).Return(&v1.GetUsageStatsResponse{}, nil)
	_, _ = client.GetUsageStats(ctx, "c", 30)
}
