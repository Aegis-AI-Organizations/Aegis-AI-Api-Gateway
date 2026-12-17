package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (m *MockWorkspaceServiceClient) ListWorkspaces(ctx context.Context, in *v1.ListWorkspacesRequest, opts ...grpc.CallOption) (*v1.ListWorkspacesResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListWorkspacesResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) CreateWorkspace(ctx context.Context, in *v1.CreateWorkspaceRequest, opts ...grpc.CallOption) (*v1.CreateWorkspaceResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.CreateWorkspaceResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) SetWorkspaceVisibility(ctx context.Context, in *v1.SetWorkspaceVisibilityRequest, opts ...grpc.CallOption) (*v1.SetWorkspaceVisibilityResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.SetWorkspaceVisibilityResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) InviteWorkspaceMember(ctx context.Context, in *v1.InviteWorkspaceMemberRequest, opts ...grpc.CallOption) (*v1.InviteWorkspaceMemberResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.InviteWorkspaceMemberResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) AcceptWorkspaceInvitation(ctx context.Context, in *v1.AcceptWorkspaceInvitationRequest, opts ...grpc.CallOption) (*v1.AcceptWorkspaceInvitationResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.AcceptWorkspaceInvitationResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) ListWorkspaceMembers(ctx context.Context, in *v1.ListWorkspaceMembersRequest, opts ...grpc.CallOption) (*v1.ListWorkspaceMembersResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListWorkspaceMembersResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) UpdateWorkspaceMember(ctx context.Context, in *v1.UpdateWorkspaceMemberRequest, opts ...grpc.CallOption) (*v1.UpdateWorkspaceMemberResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.UpdateWorkspaceMemberResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) RemoveWorkspaceMember(ctx context.Context, in *v1.RemoveWorkspaceMemberRequest, opts ...grpc.CallOption) (*v1.RemoveWorkspaceMemberResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RemoveWorkspaceMemberResponse), args.Error(1)
}

func newWorkspaceTestContext(method, path string, body []byte, companyID string) (*httptest.ResponseRecorder, *gin.Context) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	if body != nil {
		c.Request = httptest.NewRequest(method, path, bytes.NewBuffer(body))
		c.Request.Header.Set("Content-Type", "application/json")
	} else {
		c.Request = httptest.NewRequest(method, path, nil)
	}
	c.Set(string(types.WorkspaceIDKey), companyID)
	return w, c
}

func TestListWorkspacesHandler(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("ListWorkspaces", mock.Anything, &v1.ListWorkspacesRequest{}).Return(&v1.ListWorkspacesResponse{
		Workspaces: []*v1.WorkspaceSummary{{Id: "ws-a", Name: "A", Visibility: "private", Role: "owner", Active: true}},
	}, nil)

	w, c := newWorkspaceTestContext(http.MethodGet, "/api/workspaces", nil, "ws-a")
	api.ListWorkspacesHandler(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string][]map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp["workspaces"], 1)
	require.Equal(t, "ws-a", resp["workspaces"][0]["id"])
}

func TestCreateWorkspaceHandler(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("CreateWorkspace", mock.Anything, &v1.CreateWorkspaceRequest{Name: "Second", Visibility: "private"}).
		Return(&v1.CreateWorkspaceResponse{Workspace: &v1.WorkspaceSummary{Id: "ws-b", Name: "Second", Visibility: "private", Role: "owner"}}, nil)

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces", []byte(`{"name":"Second","visibility":"private"}`), "ws-a")
	api.CreateWorkspaceHandler(c)

	require.Equal(t, http.StatusCreated, w.Code)
	require.Contains(t, w.Body.String(), "ws-b")
}

func TestSetWorkspaceVisibilityHandlerRejectsConversionWithMembers(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("SetWorkspaceVisibility", mock.Anything, &v1.SetWorkspaceVisibilityRequest{Visibility: "private"}).
		Return(nil, status.Error(codes.FailedPrecondition, "members remain"))

	w, c := newWorkspaceTestContext(http.MethodPatch, "/api/workspaces/me/visibility", []byte(`{"visibility":"private"}`), "ws-a")
	api.SetWorkspaceVisibilityHandler(c)

	require.Equal(t, http.StatusConflict, w.Code)
}

func TestInviteWorkspaceMemberHandlerRejectsOnPrivateWorkspace(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("InviteWorkspaceMember", mock.Anything, &v1.InviteWorkspaceMemberRequest{Email: "bob@example.com", Role: "viewer"}).
		Return(nil, status.Error(codes.FailedPrecondition, "workspace is private"))

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces/me/invitations", []byte(`{"email":"bob@example.com","role":"viewer"}`), "ws-a")
	api.InviteWorkspaceMemberHandler(c)

	require.Equal(t, http.StatusConflict, w.Code)
}

func TestAcceptWorkspaceInvitationHandlerRejectsWrongEmail(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("AcceptWorkspaceInvitation", mock.Anything, &v1.AcceptWorkspaceInvitationRequest{InvitationToken: "tok"}).
		Return(nil, status.Error(codes.PermissionDenied, "wrong email"))

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces/invitations/accept", []byte(`{"invitation_token":"tok"}`), "ws-a")
	api.AcceptWorkspaceInvitationHandler(c)

	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestListWorkspaceMembersHandler(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("ListWorkspaceMembers", mock.Anything, &v1.ListWorkspaceMembersRequest{}).
		Return(&v1.ListWorkspaceMembersResponse{Members: []*v1.WorkspaceMember{{UserId: "u1", Email: "a@example.com", Role: "owner"}}}, nil)

	w, c := newWorkspaceTestContext(http.MethodGet, "/api/workspaces/me/members", nil, "ws-a")
	api.ListWorkspaceMembersHandler(c)

	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "a@example.com")
}

func TestUpdateWorkspaceMemberHandler(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("UpdateWorkspaceMember", mock.Anything, &v1.UpdateWorkspaceMemberRequest{UserId: "u2", Role: "operateur"}).
		Return(&v1.UpdateWorkspaceMemberResponse{Member: &v1.WorkspaceMember{UserId: "u2", Role: "operateur"}}, nil)

	w, c := newWorkspaceTestContext(http.MethodPatch, "/api/workspaces/me/members/u2", []byte(`{"role":"operateur"}`), "ws-a")
	c.Params = gin.Params{{Key: "id", Value: "u2"}}
	api.UpdateWorkspaceMemberHandler(c)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateWorkspaceMemberHandlerNotFound(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("UpdateWorkspaceMember", mock.Anything, &v1.UpdateWorkspaceMemberRequest{UserId: "missing", Role: "viewer"}).
		Return(nil, status.Error(codes.NotFound, "member not found"))

	w, c := newWorkspaceTestContext(http.MethodPatch, "/api/workspaces/me/members/missing", []byte(`{"role":"viewer"}`), "ws-a")
	c.Params = gin.Params{{Key: "id", Value: "missing"}}
	api.UpdateWorkspaceMemberHandler(c)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestCreateWorkspaceHandlerInvalidArgument(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("CreateWorkspace", mock.Anything, &v1.CreateWorkspaceRequest{Name: "Third", Visibility: "bogus"}).
		Return(nil, status.Error(codes.InvalidArgument, "unknown visibility"))

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces", []byte(`{"name":"Third","visibility":"bogus"}`), "ws-a")
	api.CreateWorkspaceHandler(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListWorkspacesHandlerError(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("ListWorkspaces", mock.Anything, &v1.ListWorkspacesRequest{}).
		Return(nil, status.Error(codes.Unknown, "boom"))

	w, c := newWorkspaceTestContext(http.MethodGet, "/api/workspaces", nil, "ws-a")
	api.ListWorkspacesHandler(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestCreateWorkspaceHandlerInvalidBody(t *testing.T) {
	api := &handlers.API{GRPCClient: &agrpc.Client{}}

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces", []byte(`{"name":""}`), "ws-a")
	api.CreateWorkspaceHandler(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSetWorkspaceVisibilityHandlerInvalidBody(t *testing.T) {
	api := &handlers.API{GRPCClient: &agrpc.Client{}}

	w, c := newWorkspaceTestContext(http.MethodPatch, "/api/workspaces/me/visibility", []byte(`{}`), "ws-a")
	api.SetWorkspaceVisibilityHandler(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestInviteWorkspaceMemberHandlerInvalidBody(t *testing.T) {
	api := &handlers.API{GRPCClient: &agrpc.Client{}}

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces/me/invitations", []byte(`{"email":"not-an-email","role":"viewer"}`), "ws-a")
	api.InviteWorkspaceMemberHandler(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAcceptWorkspaceInvitationHandlerInvalidBody(t *testing.T) {
	api := &handlers.API{GRPCClient: &agrpc.Client{}}

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces/invitations/accept", []byte(`{}`), "ws-a")
	api.AcceptWorkspaceInvitationHandler(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListWorkspaceMembersHandlerError(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("ListWorkspaceMembers", mock.Anything, &v1.ListWorkspaceMembersRequest{}).
		Return(nil, status.Error(codes.PermissionDenied, "not a member"))

	w, c := newWorkspaceTestContext(http.MethodGet, "/api/workspaces/me/members", nil, "ws-a")
	api.ListWorkspaceMembersHandler(c)

	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestUpdateWorkspaceMemberHandlerInvalidBody(t *testing.T) {
	api := &handlers.API{GRPCClient: &agrpc.Client{}}

	w, c := newWorkspaceTestContext(http.MethodPatch, "/api/workspaces/me/members/u2", []byte(`{}`), "ws-a")
	c.Params = gin.Params{{Key: "id", Value: "u2"}}
	api.UpdateWorkspaceMemberHandler(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateWorkspaceMemberHandlerError(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("UpdateWorkspaceMember", mock.Anything, &v1.UpdateWorkspaceMemberRequest{UserId: "owner-id", Role: "viewer"}).
		Return(nil, status.Error(codes.FailedPrecondition, "cannot demote owner"))

	w, c := newWorkspaceTestContext(http.MethodPatch, "/api/workspaces/me/members/owner-id", []byte(`{"role":"viewer"}`), "ws-a")
	c.Params = gin.Params{{Key: "id", Value: "owner-id"}}
	api.UpdateWorkspaceMemberHandler(c)

	require.Equal(t, http.StatusConflict, w.Code)
}

func TestRemoveWorkspaceMemberHandlerRejectsRemovingOwner(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}

	m.On("RemoveWorkspaceMember", mock.Anything, &v1.RemoveWorkspaceMemberRequest{UserId: "owner-id"}).
		Return(nil, status.Error(codes.FailedPrecondition, "cannot remove owner"))

	w, c := newWorkspaceTestContext(http.MethodDelete, "/api/workspaces/me/members/owner-id", nil, "ws-a")
	c.Params = gin.Params{{Key: "id", Value: "owner-id"}}
	api.RemoveWorkspaceMemberHandler(c)

	require.Equal(t, http.StatusConflict, w.Code)
}
