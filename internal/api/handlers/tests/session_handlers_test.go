package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestListSessionsHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/auth/sessions", nil)

	mockAuth.On("ListSessions", mock.Anything, &v1.ListSessionsRequest{}).
		Return(&v1.ListSessionsResponse{Sessions: []*v1.SessionInfo{{Id: "s1", IsCurrent: true}}}, nil)

	api.ListSessionsHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "s1")
	mockAuth.AssertExpectations(t)
}

func TestRevokeSessionHandler_Forbidden(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/sessions/other-user-session/revoke", nil)
	c.Params = gin.Params{{Key: "id", Value: "other-user-session"}}

	mockAuth.On("RevokeSession", mock.Anything, &v1.RevokeSessionRequest{SessionId: "other-user-session"}).
		Return(nil, status.Error(codes.PermissionDenied, "forbidden"))

	api.RevokeSessionHandler(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
	mockAuth.AssertExpectations(t)
}

func TestRevokeOtherSessionsHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{
		GRPCClient: &agrpc.Client{
			AuthService: mockAuth,
		},
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/sessions/revoke-others", nil)

	mockAuth.On("RevokeOtherSessions", mock.Anything, &v1.RevokeOtherSessionsRequest{}).
		Return(&v1.RevokeOtherSessionsResponse{RevokedCount: 2}, nil)

	api.RevokeOtherSessionsHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"revoked_count":2`)
	mockAuth.AssertExpectations(t)
}

func TestSessionHandlers_EmitZeroValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("ListSessions", mock.Anything, &v1.ListSessionsRequest{}).
		Return(&v1.ListSessionsResponse{}, nil)
	mockAuth.On("RevokeOtherSessions", mock.Anything, &v1.RevokeOtherSessionsRequest{}).
		Return(&v1.RevokeOtherSessionsResponse{}, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/auth/sessions", nil)
	api.ListSessionsHandler(c)
	assert.Contains(t, w.Body.String(), `"sessions":[]`)

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/sessions/revoke-others", nil)
	api.RevokeOtherSessionsHandler(c)
	assert.Contains(t, w.Body.String(), `"revoked_count":0`)
}
