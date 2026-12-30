package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (m *MockAuthServiceClient) RequestSecurityRecovery(ctx context.Context, in *v1.RequestSecurityRecoveryRequest, opts ...grpc.CallOption) (*v1.RequestSecurityRecoveryResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.RequestSecurityRecoveryResponse), args.Error(1)
}

func (m *MockAuthServiceClient) GetSecurityRecovery(ctx context.Context, in *v1.GetSecurityRecoveryRequest, opts ...grpc.CallOption) (*v1.GetSecurityRecoveryResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.GetSecurityRecoveryResponse), args.Error(1)
}

func (m *MockAuthServiceClient) CancelSecurityRecovery(ctx context.Context, in *v1.CancelSecurityRecoveryRequest, opts ...grpc.CallOption) (*v1.CancelSecurityRecoveryResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.CancelSecurityRecoveryResponse), args.Error(1)
}

func (m *MockAuthServiceClient) CompleteSecurityRecovery(ctx context.Context, in *v1.CompleteSecurityRecoveryRequest, opts ...grpc.CallOption) (*v1.CompleteSecurityRecoveryResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.CompleteSecurityRecoveryResponse), args.Error(1)
}

func (m *MockAuthServiceClient) CancelMySecurityRecovery(ctx context.Context, in *v1.CancelMySecurityRecoveryRequest, opts ...grpc.CallOption) (*v1.CancelMySecurityRecoveryResponse, error) {
	args := m.Called(ctx, in)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*v1.CancelMySecurityRecoveryResponse), args.Error(1)
}

var recoveryErrorCases = map[codes.Code]int{
	codes.Unauthenticated:    http.StatusUnauthorized,
	codes.NotFound:           http.StatusNotFound,
	codes.FailedPrecondition: http.StatusConflict,
	codes.ResourceExhausted:  http.StatusTooManyRequests,
	codes.Unavailable:        http.StatusServiceUnavailable,
	codes.InvalidArgument:    http.StatusBadRequest,
}

func TestRecoveryRequest_Success(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("RequestSecurityRecovery", mock.Anything, &v1.RequestSecurityRecoveryRequest{Email: "a@b.com"}).
		Return(&v1.RequestSecurityRecoveryResponse{}, nil)
	w := runPasskey(api.RequestSecurityRecoveryHandler, "POST", "/x", `{"email":"a@b.com"}`, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"success":true}`, w.Body.String())
}

func TestRecoveryRequest_BadBody(t *testing.T) {
	api, m := newPasskeyAPI()
	for _, body := range []string{`{}`, `{"email":""}`, `{"email":"nope"}`, ``} {
		w := runPasskey(api.RequestSecurityRecoveryHandler, "POST", "/x", body, nil)
		assert.Equal(t, http.StatusBadRequest, w.Code, body)
	}
	m.AssertNotCalled(t, "RequestSecurityRecovery", mock.Anything, mock.Anything)
}

func TestRecoveryRequest_OnlyThrottleErrorsSurface(t *testing.T) {
	for code, want := range map[codes.Code]int{
		codes.ResourceExhausted:  http.StatusTooManyRequests,
		codes.Unavailable:        http.StatusServiceUnavailable,
		codes.NotFound:           http.StatusOK,
		codes.FailedPrecondition: http.StatusOK,
		codes.Internal:           http.StatusOK,
	} {
		api, m := newPasskeyAPI()
		m.On("RequestSecurityRecovery", mock.Anything, mock.Anything).Return(nil, status.Error(code, "x"))
		w := runPasskey(api.RequestSecurityRecoveryHandler, "POST", "/x", `{"email":"a@b.com"}`, nil)
		assert.Equal(t, want, w.Code, code.String())
		assert.NotContains(t, w.Body.String(), "a@b.com")
	}
}

func TestRecoveryStatus_Success(t *testing.T) {
	api, m := newPasskeyAPI()
	exec := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)
	exp := exec.Add(96 * time.Hour)
	m.On("GetSecurityRecovery", mock.Anything, &v1.GetSecurityRecoveryRequest{Token: "tok"}).
		Return(&v1.GetSecurityRecoveryResponse{Status: "pending", ExecutableAt: timestamppb.New(exec), ExpiresAt: timestamppb.New(exp)}, nil)
	w := runPasskey(api.GetSecurityRecoveryHandler, "GET", "/x?token=tok", ``, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"status":"pending","executable_at":"2027-01-02T03:04:05Z","expires_at":"2027-01-06T03:04:05Z"}`, w.Body.String())
}

func TestRecoveryStatus_MissingToken(t *testing.T) {
	api, m := newPasskeyAPI()
	w := runPasskey(api.GetSecurityRecoveryHandler, "GET", "/x", ``, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	m.AssertNotCalled(t, "GetSecurityRecovery", mock.Anything, mock.Anything)
}

func TestRecoveryCancel_Success(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("CancelSecurityRecovery", mock.Anything, &v1.CancelSecurityRecoveryRequest{Token: "tok"}).
		Return(&v1.CancelSecurityRecoveryResponse{Success: true}, nil)
	w := runPasskey(api.CancelSecurityRecoveryHandler, "POST", "/x", `{"token":"tok"}`, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"success":true}`, w.Body.String())
}

func TestRecoveryCancel_MissingToken(t *testing.T) {
	api, m := newPasskeyAPI()
	for _, body := range []string{`{}`, `{"token":""}`, ``} {
		w := runPasskey(api.CancelSecurityRecoveryHandler, "POST", "/x", body, nil)
		assert.Equal(t, http.StatusBadRequest, w.Code, body)
	}
	m.AssertNotCalled(t, "CancelSecurityRecovery", mock.Anything, mock.Anything)
}

func TestRecoveryComplete_Success(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("CompleteSecurityRecovery", mock.Anything, &v1.CompleteSecurityRecoveryRequest{Token: "tok", Password: "pw"}).
		Return(&v1.CompleteSecurityRecoveryResponse{Success: true}, nil)
	w := runPasskey(api.CompleteSecurityRecoveryHandler, "POST", "/x", `{"token":"tok","password":"pw"}`, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"success":true}`, w.Body.String())
}

func TestRecoveryComplete_MissingFields(t *testing.T) {
	api, m := newPasskeyAPI()
	for _, body := range []string{`{}`, `{"token":"tok"}`, `{"password":"pw"}`, `{"token":"","password":"pw"}`, `{"token":"tok","password":""}`, ``} {
		w := runPasskey(api.CompleteSecurityRecoveryHandler, "POST", "/x", body, nil)
		assert.Equal(t, http.StatusBadRequest, w.Code, body)
	}
	m.AssertNotCalled(t, "CompleteSecurityRecovery", mock.Anything, mock.Anything)
}

func TestRecoveryErrorMapping(t *testing.T) {
	type route struct {
		method, body, rpc string
		h                 func(*handlers.API) func(*gin.Context)
	}
	routes := []route{
		{"GET", ``, "GetSecurityRecovery", func(a *handlers.API) func(*gin.Context) { return a.GetSecurityRecoveryHandler }},
		{"POST", `{"token":"s3cret-tok"}`, "CancelSecurityRecovery", func(a *handlers.API) func(*gin.Context) { return a.CancelSecurityRecoveryHandler }},
		{"POST", `{"token":"s3cret-tok","password":"s3cret-pw"}`, "CompleteSecurityRecovery", func(a *handlers.API) func(*gin.Context) { return a.CompleteSecurityRecoveryHandler }},
		{"POST", ``, "CancelMySecurityRecovery", func(a *handlers.API) func(*gin.Context) { return a.CancelMySecurityRecoveryHandler }},
	}
	for _, r := range routes {
		for code, want := range recoveryErrorCases {
			api, m := newPasskeyAPI()
			m.On(r.rpc, mock.Anything, mock.Anything).Return(nil, status.Error(code, "detail s3cret-tok s3cret-pw"))
			w := runPasskey(r.h(api), r.method, "/x?token=s3cret-tok", r.body, nil)
			assert.Equal(t, want, w.Code, r.rpc+" "+code.String())
			assert.NotContains(t, w.Body.String(), "s3cret")
			if code == codes.Unauthenticated {
				assert.JSONEq(t, `{"error":"invalid_password"}`, w.Body.String())
			}
		}
	}
}

func TestRecoveryCancelMine_Success(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("CancelMySecurityRecovery", mock.Anything, &v1.CancelMySecurityRecoveryRequest{}).
		Return(&v1.CancelMySecurityRecoveryResponse{CancelledCount: 2}, nil)
	w := runPasskey(api.CancelMySecurityRecoveryHandler, "POST", "/x", ``, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"cancelled_count":2}`, w.Body.String())
}

func TestGetMe_PendingSecurityRecovery(t *testing.T) {
	api, m := newPasskeyAPI()
	at := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)
	m.On("GetMe", mock.Anything, mock.Anything).
		Return(&v1.GetMeResponse{Id: "u1", PendingSecurityRecoveryAt: timestamppb.New(at)}, nil)
	w := runPasskey(api.GetMeHandler, "GET", "/x", ``, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "2027-01-02T03:04:05Z", resp["pending_security_recovery_at"])
	assert.Equal(t, "u1", resp["id"])
}

func TestGetMe_NoPendingSecurityRecovery(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("GetMe", mock.Anything, mock.Anything).Return(&v1.GetMeResponse{Id: "u1"}, nil)
	w := runPasskey(api.GetMeHandler, "GET", "/x", ``, nil)
	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	_, present := resp["pending_security_recovery_at"]
	assert.False(t, present)
}
