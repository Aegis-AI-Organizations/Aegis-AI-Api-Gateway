package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MockNotificationServiceClient struct {
	v1.NotificationServiceClient
	mock.Mock
}

func (m *MockNotificationServiceClient) ListNotifications(ctx context.Context, in *v1.ListNotificationsRequest, opts ...grpc.CallOption) (*v1.ListNotificationsResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.ListNotificationsResponse), args.Error(1)
}

func (m *MockNotificationServiceClient) MarkNotificationsRead(ctx context.Context, in *v1.MarkNotificationsReadRequest, opts ...grpc.CallOption) (*v1.MarkNotificationsReadResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.MarkNotificationsReadResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) GetWorkspaceInvitation(ctx context.Context, in *v1.GetWorkspaceInvitationRequest, opts ...grpc.CallOption) (*v1.GetWorkspaceInvitationResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.GetWorkspaceInvitationResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) AcceptWorkspaceInvitationById(ctx context.Context, in *v1.AcceptWorkspaceInvitationByIdRequest, opts ...grpc.CallOption) (*v1.AcceptWorkspaceInvitationResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.AcceptWorkspaceInvitationResponse), args.Error(1)
}

func (m *MockWorkspaceServiceClient) DeclineWorkspaceInvitation(ctx context.Context, in *v1.DeclineWorkspaceInvitationRequest, opts ...grpc.CallOption) (*v1.DeclineWorkspaceInvitationResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.DeclineWorkspaceInvitationResponse), args.Error(1)
}

func TestListNotificationsHandler(t *testing.T) {
	m := new(MockNotificationServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{NotificationService: m}}
	created := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

	m.On("ListNotifications", mock.Anything, &v1.ListNotificationsRequest{Limit: 10, Before: "2026-12-27T11:00:00Z"}).Return(&v1.ListNotificationsResponse{
		Notifications: []*v1.Notification{
			{Id: "n1", Type: "workspace_invitation", WorkspaceId: "ws-a", PayloadJson: `{"role":"viewer"}`, CreatedAt: timestamppb.New(created), Read: false, ActionState: "pending"},
			{Id: "n2", Type: "x", PayloadJson: `not json`, CreatedAt: timestamppb.New(created)},
			{Id: "n3", Type: "x", PayloadJson: ``, CreatedAt: timestamppb.New(created)},
		},
		UnreadCount: 2,
	}, nil)

	w, c := newWorkspaceTestContext(http.MethodGet, "/api/notifications?limit=10&before=2026-12-27T11:00:00Z", nil, "ws-a")
	api.ListNotificationsHandler(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Notifications []map[string]interface{} `json:"notifications"`
		UnreadCount   int                      `json:"unread_count"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 2, resp.UnreadCount)
	require.Len(t, resp.Notifications, 3)
	n := resp.Notifications[0]
	require.Equal(t, "n1", n["id"])
	require.Equal(t, "ws-a", n["workspace_id"])
	require.Equal(t, "2026-12-27T10:00:00Z", n["created_at"])
	require.Equal(t, "pending", n["action_state"])
	require.Equal(t, false, n["read"])
	require.Equal(t, map[string]interface{}{"role": "viewer"}, n["payload"])
	require.Equal(t, map[string]interface{}{}, resp.Notifications[1]["payload"])
	require.Equal(t, map[string]interface{}{}, resp.Notifications[2]["payload"])
}

func TestListNotificationsHandlerBadLimit(t *testing.T) {
	api := &handlers.API{GRPCClient: &agrpc.Client{NotificationService: new(MockNotificationServiceClient)}}
	w, c := newWorkspaceTestContext(http.MethodGet, "/api/notifications?limit=abc", nil, "ws-a")
	api.ListNotificationsHandler(c)
	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListNotificationsHandlerPermissionDenied(t *testing.T) {
	m := new(MockNotificationServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{NotificationService: m}}
	m.On("ListNotifications", mock.Anything, mock.Anything).Return(nil, status.Error(codes.PermissionDenied, "no"))
	w, c := newWorkspaceTestContext(http.MethodGet, "/api/notifications", nil, "ws-a")
	api.ListNotificationsHandler(c)
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestMarkNotificationsReadHandler(t *testing.T) {
	m := new(MockNotificationServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{NotificationService: m}}
	m.On("MarkNotificationsRead", mock.Anything, &v1.MarkNotificationsReadRequest{Ids: []string{"a", "b"}}).Return(&v1.MarkNotificationsReadResponse{UnreadCount: 4}, nil)

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/notifications/read", []byte(`{"ids":["a","b"]}`), "ws-a")
	api.MarkNotificationsReadHandler(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]int
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 4, resp["unread_count"])
}

func TestMarkNotificationsReadHandlerAll(t *testing.T) {
	m := new(MockNotificationServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{NotificationService: m}}
	m.On("MarkNotificationsRead", mock.Anything, &v1.MarkNotificationsReadRequest{All: true}).Return(&v1.MarkNotificationsReadResponse{}, nil)
	w, c := newWorkspaceTestContext(http.MethodPost, "/api/notifications/read", []byte(`{"all":true}`), "ws-a")
	api.MarkNotificationsReadHandler(c)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestMarkNotificationsReadHandlerBadBody(t *testing.T) {
	api := &handlers.API{GRPCClient: &agrpc.Client{NotificationService: new(MockNotificationServiceClient)}}
	w, c := newWorkspaceTestContext(http.MethodPost, "/api/notifications/read", []byte(`{bad`), "ws-a")
	api.MarkNotificationsReadHandler(c)
	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMarkNotificationsReadHandlerNotFound(t *testing.T) {
	m := new(MockNotificationServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{NotificationService: m}}
	m.On("MarkNotificationsRead", mock.Anything, mock.Anything).Return(nil, status.Error(codes.NotFound, "no"))
	w, c := newWorkspaceTestContext(http.MethodPost, "/api/notifications/read", []byte(`{"all":true}`), "ws-a")
	api.MarkNotificationsReadHandler(c)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func withID(c *gin.Context, id string) {
	c.Params = gin.Params{{Key: "id", Value: id}}
}

func TestGetWorkspaceInvitationHandler(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}
	exp := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)
	m.On("GetWorkspaceInvitation", mock.Anything, &v1.GetWorkspaceInvitationRequest{InvitationId: "inv-1"}).Return(&v1.GetWorkspaceInvitationResponse{
		Id: "inv-1", WorkspaceId: "ws-a", WorkspaceName: "A", Role: "viewer", InvitedByEmail: "o@x.io", State: "pending", ExpiresAt: timestamppb.New(exp),
	}, nil)

	w, c := newWorkspaceTestContext(http.MethodGet, "/api/workspaces/invitations/inv-1", nil, "ws-a")
	withID(c, "inv-1")
	api.GetWorkspaceInvitationHandler(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, "inv-1", resp["id"])
	require.Equal(t, "ws-a", resp["workspace_id"])
	require.Equal(t, "A", resp["workspace_name"])
	require.Equal(t, "viewer", resp["role"])
	require.Equal(t, "o@x.io", resp["invited_by_email"])
	require.Equal(t, "pending", resp["state"])
	require.Equal(t, "2027-01-02T03:04:05Z", resp["expires_at"])
}

func TestGetWorkspaceInvitationHandlerNotFound(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}
	m.On("GetWorkspaceInvitation", mock.Anything, mock.Anything).Return(nil, status.Error(codes.NotFound, "no"))
	w, c := newWorkspaceTestContext(http.MethodGet, "/api/workspaces/invitations/x", nil, "ws-a")
	withID(c, "x")
	api.GetWorkspaceInvitationHandler(c)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestAcceptWorkspaceInvitationByIDHandler(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}
	m.On("AcceptWorkspaceInvitationById", mock.Anything, &v1.AcceptWorkspaceInvitationByIdRequest{InvitationId: "inv-1"}).Return(&v1.AcceptWorkspaceInvitationResponse{
		Workspace: &v1.WorkspaceSummary{Id: "ws-a", Name: "A", Visibility: "shared", Role: "viewer"},
	}, nil)

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces/invitations/inv-1/accept", nil, "ws-a")
	withID(c, "inv-1")
	api.AcceptWorkspaceInvitationByIDHandler(c)

	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, "ws-a", resp["workspace"]["id"])
}

func TestAcceptWorkspaceInvitationByIDHandlerForbidden(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}
	m.On("AcceptWorkspaceInvitationById", mock.Anything, mock.Anything).Return(nil, status.Error(codes.PermissionDenied, "no"))
	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces/invitations/x/accept", nil, "ws-a")
	withID(c, "x")
	api.AcceptWorkspaceInvitationByIDHandler(c)
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestDeclineWorkspaceInvitationHandler(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}
	m.On("DeclineWorkspaceInvitation", mock.Anything, &v1.DeclineWorkspaceInvitationRequest{InvitationId: "inv-1"}).Return(&v1.DeclineWorkspaceInvitationResponse{}, nil)

	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces/invitations/inv-1/decline", nil, "ws-a")
	withID(c, "inv-1")
	api.DeclineWorkspaceInvitationHandler(c)
	c.Writer.WriteHeaderNow()

	require.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeclineWorkspaceInvitationHandlerNotFound(t *testing.T) {
	m := new(MockWorkspaceServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{WorkspaceService: m}}
	m.On("DeclineWorkspaceInvitation", mock.Anything, mock.Anything).Return(nil, status.Error(codes.NotFound, "no"))
	w, c := newWorkspaceTestContext(http.MethodPost, "/api/workspaces/invitations/x/decline", nil, "ws-a")
	withID(c, "x")
	api.DeclineWorkspaceInvitationHandler(c)
	require.Equal(t, http.StatusNotFound, w.Code)
}
