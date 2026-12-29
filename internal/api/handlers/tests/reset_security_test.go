package handlers_test

import (
	"context"
	"net/http"
	"testing"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (m *MockAuthServiceClient) ResetMemberSecurity(ctx context.Context, in *v1.ResetMemberSecurityRequest, opts ...grpc.CallOption) (*v1.ResetMemberSecurityResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ResetMemberSecurityResponse), args.Error(1)
}

func TestResetMemberSecurity_Success(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("ResetMemberSecurity", mock.Anything, &v1.ResetMemberSecurityRequest{UserId: "u2", OwnerPassword: "pw"}).
		Return(&v1.ResetMemberSecurityResponse{Success: true}, nil)
	w := runPasskey(api.ResetMemberSecurityHandler, "POST", "/x", `{"password":"pw"}`, gin.Params{{Key: "id", Value: "u2"}})
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"success":true}`, w.Body.String())
}

func TestResetMemberSecurity_MissingPassword(t *testing.T) {
	api, m := newPasskeyAPI()
	for _, body := range []string{`{}`, `{"password":""}`, ``} {
		w := runPasskey(api.ResetMemberSecurityHandler, "POST", "/x", body, gin.Params{{Key: "id", Value: "u2"}})
		assert.Equal(t, http.StatusBadRequest, w.Code, body)
	}
	m.AssertNotCalled(t, "ResetMemberSecurity", mock.Anything, mock.Anything)
}

func TestResetMemberSecurity_ErrorMapping(t *testing.T) {
	cases := map[codes.Code]int{
		codes.Unauthenticated:    http.StatusUnauthorized,
		codes.PermissionDenied:   http.StatusForbidden,
		codes.NotFound:           http.StatusNotFound,
		codes.FailedPrecondition: http.StatusConflict,
		codes.ResourceExhausted:  http.StatusTooManyRequests,
		codes.Unavailable:        http.StatusServiceUnavailable,
		codes.InvalidArgument:    http.StatusBadRequest,
	}
	for code, want := range cases {
		api, m := newPasskeyAPI()
		m.On("ResetMemberSecurity", mock.Anything, mock.Anything).Return(nil, status.Error(code, "detail s3cret-pw"))
		w := runPasskey(api.ResetMemberSecurityHandler, "POST", "/x", `{"password":"s3cret-pw"}`, gin.Params{{Key: "id", Value: "u2"}})
		assert.Equal(t, want, w.Code, code.String())
		assert.NotContains(t, w.Body.String(), "s3cret-pw")
		if code == codes.Unauthenticated {
			assert.JSONEq(t, `{"error":"invalid_password"}`, w.Body.String())
		}
	}
}

func TestListWorkspaceMembers_SecurityResettable(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}
	m.On("ListWorkspaceMembers", mock.Anything, &v1.ListWorkspaceMembersRequest{}).
		Return(&v1.ListWorkspaceMembersResponse{Members: []*v1.WorkspaceMember{{UserId: "u1", Email: "a@example.com", Role: "operateur", SecurityResettable: true}}}, nil)
	w, c := newWorkspaceTestContext(http.MethodGet, "/api/workspaces/me/members", nil, "ws-a")
	api.ListWorkspaceMembersHandler(c)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"security_resettable":true`)
}
