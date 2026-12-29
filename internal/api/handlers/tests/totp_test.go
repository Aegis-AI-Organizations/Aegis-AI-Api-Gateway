package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStartTotpEnrollmentHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("StartTotpEnrollment", mock.Anything, &v1.StartTotpEnrollmentRequest{}).
		Return(&v1.StartTotpEnrollmentResponse{Secret: "SECRET", OtpauthUri: "otpauth://totp/x"}, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/totp/enroll/start", nil)

	api.StartTotpEnrollmentHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "SECRET", resp["secret"])
	assert.Equal(t, "otpauth://totp/x", resp["otpauth_uri"])
}

func TestStartTotpEnrollmentHandler_Error(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("StartTotpEnrollment", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.Unauthenticated, "unauthenticated"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/totp/enroll/start", nil)

	api.StartTotpEnrollmentHandler(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestConfirmTotpEnrollmentHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("ConfirmTotpEnrollment", mock.Anything, &v1.ConfirmTotpEnrollmentRequest{Code: "123456"}).
		Return(&v1.ConfirmTotpEnrollmentResponse{Success: true}, nil)

	payload := map[string]string{"code": "123456"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/totp/enroll/confirm", bytes.NewBuffer(body))

	api.ConfirmTotpEnrollmentHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
}

func TestConfirmTotpEnrollmentHandler_WrongCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("ConfirmTotpEnrollment", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.InvalidArgument, "wrong code"))

	payload := map[string]string{"code": "000000"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/totp/enroll/confirm", bytes.NewBuffer(body))

	api.ConfirmTotpEnrollmentHandler(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDisableTotpHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("DisableTotp", mock.Anything, &v1.DisableTotpRequest{Password: "pw", Code: "123456"}).
		Return(&v1.DisableTotpResponse{Success: true}, nil)

	payload := map[string]string{"password": "pw", "code": "123456"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/totp/disable", bytes.NewBuffer(body))

	api.DisableTotpHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
}

func TestDisableTotpHandler_WrongPasswordOrCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("DisableTotp", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.InvalidArgument, "wrong password or code"))

	payload := map[string]string{"password": "wrong", "code": "000000"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/totp/disable", bytes.NewBuffer(body))

	api.DisableTotpHandler(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestVerifyTotpLoginHandler_Success_SetsCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("VerifyTotpLogin", mock.Anything, &v1.VerifyTotpLoginRequest{MfaToken: "mfa-tok", Code: "123456"}).
		Return(&v1.VerifyTotpLoginResponse{AccessToken: "access", RefreshToken: "refresh"}, nil)

	payload := map[string]string{"mfa_token": "mfa-tok", "code": "123456"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/login/totp", bytes.NewBuffer(body))

	api.VerifyTotpLoginHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "access", resp["access_token"])

	cookies := w.Result().Cookies()
	var found bool
	for _, cookie := range cookies {
		if cookie.Name == "refresh_token" {
			assert.Equal(t, "refresh", cookie.Value)
			assert.True(t, cookie.HttpOnly)
			found = true
		}
	}
	assert.True(t, found, "expected refresh_token cookie to be set")
}

func TestVerifyTotpLoginHandler_WrongCode_NoCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("VerifyTotpLogin", mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.InvalidArgument, "wrong code"))

	payload := map[string]string{"mfa_token": "mfa-tok", "code": "000000"}
	body, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/login/totp", bytes.NewBuffer(body))

	api.VerifyTotpLoginHandler(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Empty(t, w.Header().Values("Set-Cookie"), "no cookie should be set on failure")
}

func TestRegenerateRecoveryCodesHandler_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	mockAuth.On("RegenerateRecoveryCodes", mock.Anything, &v1.RegenerateRecoveryCodesRequest{Password: "pw", Code: "123456"}).
		Return(&v1.RegenerateRecoveryCodesResponse{RecoveryCodes: []string{"AAAAA-BBBBB", "CCCCC-DDDDD"}}, nil)

	body, _ := json.Marshal(map[string]string{"password": "pw", "code": "123456"})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/totp/recovery/regenerate", bytes.NewBuffer(body))

	api.RegenerateRecoveryCodesHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	codesOut, ok := resp["recovery_codes"].([]interface{})
	require.True(t, ok)
	assert.Equal(t, []interface{}{"AAAAA-BBBBB", "CCCCC-DDDDD"}, codesOut)
}

func TestRegenerateRecoveryCodesHandler_MissingFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockAuth := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}

	for _, payload := range []map[string]string{{"password": "pw"}, {"code": "123456"}, {}} {
		body, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request, _ = http.NewRequest("POST", "/auth/totp/recovery/regenerate", bytes.NewBuffer(body))

		api.RegenerateRecoveryCodesHandler(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	}
	mockAuth.AssertNotCalled(t, "RegenerateRecoveryCodes", mock.Anything, mock.Anything)
}

func TestRegenerateRecoveryCodesHandler_GRPCErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"wrong password", status.Error(codes.Unauthenticated, "wrong password"), http.StatusUnauthorized},
		{"wrong code", status.Error(codes.InvalidArgument, "wrong code"), http.StatusBadRequest},
		{"2fa disabled", status.Error(codes.FailedPrecondition, "totp not enabled"), http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockAuth := new(MockAuthServiceClient)
			api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}
			mockAuth.On("RegenerateRecoveryCodes", mock.Anything, mock.Anything).Return(nil, tt.err)

			body, _ := json.Marshal(map[string]string{"password": "pw", "code": "000000"})
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest("POST", "/auth/totp/recovery/regenerate", bytes.NewBuffer(body))

			api.RegenerateRecoveryCodesHandler(c)

			assert.Equal(t, tt.want, w.Code)
		})
	}
}
