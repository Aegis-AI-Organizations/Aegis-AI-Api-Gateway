package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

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

func (m *MockAuthServiceClient) ForgotPassword(ctx context.Context, in *v1.ForgotPasswordRequest, opts ...grpc.CallOption) (*v1.ForgotPasswordResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ForgotPasswordResponse), args.Error(1)
}

func (m *MockAuthServiceClient) ResetPassword(ctx context.Context, in *v1.ResetPasswordRequest, opts ...grpc.CallOption) (*v1.ResetPasswordResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ResetPasswordResponse), args.Error(1)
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

func (m *MockAuthServiceClient) ListMyActivity(ctx context.Context, in *v1.ListMyActivityRequest, opts ...grpc.CallOption) (*v1.ListMyActivityResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListMyActivityResponse), args.Error(1)
}

func (m *MockAuthServiceClient) ListSessions(ctx context.Context, in *v1.ListSessionsRequest, opts ...grpc.CallOption) (*v1.ListSessionsResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListSessionsResponse), args.Error(1)
}

func (m *MockAuthServiceClient) RevokeSession(ctx context.Context, in *v1.RevokeSessionRequest, opts ...grpc.CallOption) (*v1.RevokeSessionResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RevokeSessionResponse), args.Error(1)
}

func (m *MockAuthServiceClient) RevokeOtherSessions(ctx context.Context, in *v1.RevokeOtherSessionsRequest, opts ...grpc.CallOption) (*v1.RevokeOtherSessionsResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RevokeOtherSessionsResponse), args.Error(1)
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

func TestLoginHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	payload := map[string]string{"email": "test@example.com", "password": "password"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))

	mockAuth.On("Login", mock.Anything, &v1.LoginRequest{Email: "test@example.com", Password: "password"}).
		Return(&v1.LoginResponse{AccessToken: "access", RefreshToken: "refresh"}, nil)

	api.LoginHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, "access", resp["access_token"])

	// Check cookie
	cookies := w.Result().Cookies()
	var found bool
	for _, cookie := range cookies {
		if cookie.Name == "refresh_token" {
			assert.Equal(t, "refresh", cookie.Value)
			assert.True(t, cookie.HttpOnly)
			assert.False(t, cookie.Secure) // TestMode is not ReleaseMode
			found = true
		}
	}
	assert.True(t, found)
}

func TestLoginHandler_InvalidInput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	api := &handlers.API{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBufferString("invalid json"))

	api.LoginHandler(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestLoginHandler_GRPCError_Unauthenticated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	payload := map[string]string{"email": "test@example.com", "password": "wrong"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))

	mockAuth.On("Login", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.Unauthenticated, "invalid credentials"))

	api.LoginHandler(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLoginHandler_GRPCError_Internal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	payload := map[string]string{"email": "test@example.com", "password": "any"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))

	mockAuth.On("Login", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.Internal, "internal fail"))

	api.LoginHandler(c)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestSetupPasswordHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	payload := map[string]string{
		"token":    "aegis_inv_token",
		"password": "NewStrongPassword123!",
	}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/setup-password", bytes.NewBuffer(body))

	mockAuth.On("SetupPassword", mock.Anything, &v1.SetupPasswordRequest{
		InvitationToken: "aegis_inv_token",
		NewPassword:     "NewStrongPassword123!",
	}).Return(&v1.SetupPasswordResponse{
		AccessToken:  "access",
		RefreshToken: "refresh",
		AgentToken:   "ag_once",
		ExpiresAt:    timestamppb.New(time.Now().Add(20 * time.Minute)),
	}, nil)

	api.SetupPasswordHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "access", resp["access_token"])
	assert.Equal(t, "ag_once", resp["agent_token"])
	assert.NotEmpty(t, resp["agent_token_expires_at"])
	assert.Equal(t, float64(900), resp["expires_in"])

	cookies := w.Result().Cookies()
	var found bool
	for _, cookie := range cookies {
		if cookie.Name == "refresh_token" {
			assert.Equal(t, "refresh", cookie.Value)
			assert.True(t, cookie.HttpOnly)
			found = true
		}
	}
	assert.True(t, found)
}

func TestSetupPasswordHandler_CollaboratorHasNoAgentTokenExpiry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	payload := map[string]string{
		"token":    "aegis_inv_token",
		"password": "NewStrongPassword123!",
	}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/setup-password", bytes.NewBuffer(body))

	mockAuth.On("SetupPassword", mock.Anything, mock.Anything).
		Return(&v1.SetupPasswordResponse{AccessToken: "access", RefreshToken: "refresh"}, nil)

	api.SetupPasswordHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "", resp["agent_token_expires_at"])
}

func TestSetupPasswordHandler_InvalidPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)
	api := &handlers.API{}

	payload := map[string]string{"token": "aegis_inv_token", "password": "weak"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/setup-password", bytes.NewBuffer(body))

	api.SetupPasswordHandler(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSetupPasswordHandler_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	payload := map[string]string{
		"token":    "bad",
		"password": "NewStrongPassword123!",
	}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/setup-password", bytes.NewBuffer(body))

	mockAuth.On("SetupPassword", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.Unauthenticated, "invalid token"))

	api.SetupPasswordHandler(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRefreshHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/refresh", nil)
	c.Request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-refresh"})

	mockAuth.On("Refresh", mock.Anything, &v1.RefreshRequest{RefreshToken: "old-refresh"}).
		Return(&v1.RefreshResponse{AccessToken: "new-access"}, nil)

	api.RefreshHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, "new-access", resp["access_token"])
}

func TestRefreshHandler_EmptyRefreshTokenKeepsCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/refresh", nil)
	c.Request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-refresh"})

	// Older Brain: no rotated refresh token in the response.
	mockAuth.On("Refresh", mock.Anything, &v1.RefreshRequest{RefreshToken: "old-refresh"}).
		Return(&v1.RefreshResponse{AccessToken: "new-access"}, nil)

	api.RefreshHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	for _, cookie := range w.Result().Cookies() {
		assert.NotEqual(t, "refresh_token", cookie.Name, "must not overwrite the cookie")
	}
}

func TestRefreshHandler_MissingCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	api := &handlers.API{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/refresh", nil)

	api.RefreshHandler(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogoutHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/logout", nil)
	c.Request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "refresh-to-clear"})

	mockAuth.On("Logout", mock.Anything, &v1.LogoutRequest{RefreshToken: "refresh-to-clear"}).
		Return(&v1.LogoutResponse{Success: true}, nil)

	api.LogoutHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)

	// Check cookie cleared
	cookies := w.Result().Cookies()
	var found bool
	for _, cookie := range cookies {
		if cookie.Name == "refresh_token" {
			assert.Equal(t, "", cookie.Value)
			assert.Equal(t, -1, cookie.MaxAge)
			found = true
		}
	}
	assert.True(t, found)
}

func TestRefreshHandler_GRPCError_Unauthenticated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/refresh", nil)
	c.Request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "invalid-token"})

	mockAuth.On("Refresh", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.Unauthenticated, "invalid token"))

	api.RefreshHandler(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRefreshHandler_GRPCError_Internal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/refresh", nil)
	c.Request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "token"})

	mockAuth.On("Refresh", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.Internal, "internal fail"))

	api.RefreshHandler(c)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestLogoutHandler_MissingCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	api := &handlers.API{}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/logout", nil)

	api.LogoutHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetMeHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/auth/me", nil)

	mockAuth.On("GetMe", mock.Anything, &v1.GetMeRequest{}).
		Return(&v1.GetMeResponse{Id: "u1", Name: "Test User", Email: "test@e.com"}, nil)

	api.GetMeHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	assert.Equal(t, "u1", resp["id"])
	assert.Equal(t, "Test User", resp["name"])
}

func TestGetMeHandler_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/auth/me", nil)

	mockAuth.On("GetMe", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.NotFound, "not found"))

	api.GetMeHandler(c)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetMeHandler_GRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/auth/me", nil)

	mockAuth.On("GetMe", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.Internal, "fail"))

	api.GetMeHandler(c)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func runAuthHandler(t *testing.T, h func(*gin.Context), path string, payload map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", path, bytes.NewBuffer(body))
	h(c)
	return w
}

func TestForgotPasswordHandler_AlwaysReturnsGenericSuccess_KnownEmail(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}
	mockAuth.On("ForgotPassword", mock.Anything, mock.Anything).Return(&v1.ForgotPasswordResponse{}, nil)

	w := runAuthHandler(t, api.ForgotPasswordHandler, "/auth/forgot-password", map[string]string{"email": "user@example.com"})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, map[string]interface{}{"message": "Si ce compte existe, un email a été envoyé."}, resp)
}

func TestForgotPasswordHandler_AlwaysReturnsGenericSuccess_GRPCError(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}
	mockAuth.On("ForgotPassword", mock.Anything, mock.Anything).Return(nil, status.Error(codes.Internal, "boom"))

	w := runAuthHandler(t, api.ForgotPasswordHandler, "/auth/forgot-password", map[string]string{"email": "user@example.com"})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, map[string]interface{}{"message": "Si ce compte existe, un email a été envoyé."}, resp)

	// Byte-identical to the known-email response.
	mockOK := new(MockAuthServiceClient)
	apiOK := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockOK}}
	mockOK.On("ForgotPassword", mock.Anything, mock.Anything).Return(&v1.ForgotPasswordResponse{}, nil)
	wOK := runAuthHandler(t, apiOK.ForgotPasswordHandler, "/auth/forgot-password", map[string]string{"email": "user@example.com"})
	assert.Equal(t, wOK.Code, w.Code)
	assert.Equal(t, wOK.Body.String(), w.Body.String())
}

func TestForgotPasswordHandler_InvalidEmailFormat(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	w := runAuthHandler(t, api.ForgotPasswordHandler, "/auth/forgot-password", map[string]string{"email": "not-an-email"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockAuth.AssertNotCalled(t, "ForgotPassword", mock.Anything, mock.Anything)
}

func TestResetPasswordHandler_Success(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}
	mockAuth.On("ResetPassword", mock.Anything, mock.Anything).Return(&v1.ResetPasswordResponse{Success: true}, nil)

	w := runAuthHandler(t, api.ResetPasswordHandler, "/auth/reset-password", map[string]string{"token": "tok", "password": "NewStrongPassword123!"})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
}

func TestResetPasswordHandler_InvalidToken(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}
	mockAuth.On("ResetPassword", mock.Anything, mock.Anything).Return(nil, status.Error(codes.Unauthenticated, "invalid"))

	w := runAuthHandler(t, api.ResetPasswordHandler, "/auth/reset-password", map[string]string{"token": "bad", "password": "NewStrongPassword123!"})

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "Lien invalide ou expiré", resp["error"])
}

func TestResetPasswordHandler_WeakPassword(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	w := runAuthHandler(t, api.ResetPasswordHandler, "/auth/reset-password", map[string]string{"token": "tok", "password": "short"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockAuth.AssertNotCalled(t, "ResetPassword", mock.Anything, mock.Anything)
}

func TestLoginHandler_RequiresTotp_NoCookieSet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	payload := map[string]string{"email": "test@example.com", "password": "password"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))

	mockAuth.On("Login", mock.Anything, &v1.LoginRequest{Email: "test@example.com", Password: "password"}).
		Return(&v1.LoginResponse{RequiresTotp: true, MfaToken: "xyz"}, nil)

	api.LoginHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, map[string]interface{}{"requires_totp": true, "mfa_methods": []interface{}{}, "mfa_token": "xyz"}, resp)

	assert.Empty(t, w.Header().Values("Set-Cookie"), "refresh_token cookie must not be set when TOTP is required")
}

func TestLoginHandler_ForwardsClientIPAndUserAgent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	var capturedMD metadata.MD
	mockAuth.On("Login", mock.MatchedBy(func(ctx context.Context) bool {
		capturedMD, _ = metadata.FromOutgoingContext(ctx)
		return true
	}), &v1.LoginRequest{Email: "test@example.com", Password: "password"}).
		Return(&v1.LoginResponse{AccessToken: "access", RefreshToken: "refresh"}, nil)

	body, _ := json.Marshal(map[string]string{"email": "test@example.com", "password": "password"})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
	c.Request.Header.Set("User-Agent", "TestAgent/1.0")
	c.Request.RemoteAddr = "203.0.113.9:1234"

	api.LoginHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "203.0.113.9", capturedMD.Get("client-ip")[0])
	assert.Equal(t, "TestAgent/1.0", capturedMD.Get("client-user-agent")[0])
}

func TestRefreshHandler_RewritesRefreshCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}
	mockAuth.On("Refresh", mock.Anything, &v1.RefreshRequest{RefreshToken: "old-token"}).
		Return(&v1.RefreshResponse{AccessToken: "new-access", RefreshToken: "new-refresh"}, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/refresh", nil)
	c.Request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-token"})

	api.RefreshHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	found := false
	for _, ck := range w.Result().Cookies() {
		if ck.Name == "refresh_token" {
			assert.Equal(t, "new-refresh", ck.Value)
			found = true
		}
	}
	assert.True(t, found, "expected refresh_token cookie to be rewritten")
}
