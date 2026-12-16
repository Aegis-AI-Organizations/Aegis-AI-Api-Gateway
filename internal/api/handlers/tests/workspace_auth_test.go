package handlers_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type workspaceAuthMock struct {
	v1.AuthServiceClient
	register func(*v1.RegisterRequest) (*v1.RegisterResponse, error)
	switchTo func(*v1.SwitchWorkspaceRequest) (*v1.SwitchWorkspaceResponse, error)
}

func (m workspaceAuthMock) Register(_ context.Context, req *v1.RegisterRequest, _ ...grpc.CallOption) (*v1.RegisterResponse, error) {
	return m.register(req)
}
func (m workspaceAuthMock) SwitchWorkspace(_ context.Context, req *v1.SwitchWorkspaceRequest, _ ...grpc.CallOption) (*v1.SwitchWorkspaceResponse, error) {
	return m.switchTo(req)
}

func TestRegisterWorkspaceAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := workspaceAuthMock{register: func(req *v1.RegisterRequest) (*v1.RegisterResponse, error) {
		require.Equal(t, "Ada", req.Name)
		require.Equal(t, "ada@example.com", req.Email)
		require.Equal(t, "StrongPass123!", req.Password)
		return &v1.RegisterResponse{AccessToken: "access", RefreshToken: "refresh"}, nil
	}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"name":"Ada","email":"ada@example.com","password":"StrongPass123!"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	(&handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}).RegisterHandler(c)
	require.Equal(t, http.StatusCreated, w.Code)
	require.Contains(t, w.Body.String(), `"access_token":"access"`)
	require.NotContains(t, w.Body.String(), "refresh")
	require.Len(t, w.Result().Cookies(), 1)
	require.True(t, w.Result().Cookies()[0].HttpOnly)
}

func TestRegisterDuplicateEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := workspaceAuthMock{register: func(*v1.RegisterRequest) (*v1.RegisterResponse, error) {
		return nil, status.Error(codes.AlreadyExists, "email exists")
	}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(`{"name":"Ada","email":"ada@example.com","password":"StrongPass123!"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	(&handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}).RegisterHandler(c)
	require.Equal(t, http.StatusConflict, w.Code)
}

func TestSwitchWorkspaceDeniesNonMember(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := workspaceAuthMock{switchTo: func(req *v1.SwitchWorkspaceRequest) (*v1.SwitchWorkspaceResponse, error) {
		require.Equal(t, "other", req.WorkspaceId)
		return nil, status.Error(codes.PermissionDenied, "not a member")
	}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/workspaces/other/select", nil)
	c.Params = gin.Params{{Key: "id", Value: "other"}}
	(&handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}).SwitchWorkspaceHandler(c)
	require.Equal(t, http.StatusForbidden, w.Code)
}
