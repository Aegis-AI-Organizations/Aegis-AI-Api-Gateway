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
)

func runDeviceTokenHandler(t *testing.T, h gin.HandlerFunc, body string) map[string]any {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/x", bytes.NewBufferString(body))
	h(c)
	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

func TestLoginHandler_ForwardsDeviceToken(t *testing.T) {
	m := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}
	m.On("Login", mock.Anything, &v1.LoginRequest{Email: "a@b.co", Password: "pw", DeviceToken: "aegis_dev_in"}).
		Return(&v1.LoginResponse{AccessToken: "acc", RefreshToken: "ref", DeviceToken: "aegis_dev_out"}, nil)

	resp := runDeviceTokenHandler(t, api.LoginHandler, `{"email":"a@b.co","password":"pw","device_token":"aegis_dev_in"}`)

	assert.Equal(t, "acc", resp["access_token"])
	assert.Equal(t, "aegis_dev_out", resp["device_token"])
	m.AssertExpectations(t)
}

func TestLoginHandler_DeviceTokenOmittedWhenEmpty(t *testing.T) {
	m := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}
	m.On("Login", mock.Anything, &v1.LoginRequest{Email: "a@b.co", Password: "pw"}).
		Return(&v1.LoginResponse{AccessToken: "acc", RefreshToken: "ref"}, nil)

	resp := runDeviceTokenHandler(t, api.LoginHandler, `{"email":"a@b.co","password":"pw"}`)

	assert.NotContains(t, resp, "device_token")
}

func TestLoginHandler_MfaChallengeHasNoDeviceToken(t *testing.T) {
	m := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}
	m.On("Login", mock.Anything, &v1.LoginRequest{Email: "a@b.co", Password: "pw", DeviceToken: "aegis_dev_in"}).
		Return(&v1.LoginResponse{RequiresTotp: true, MfaToken: "mfa"}, nil)

	resp := runDeviceTokenHandler(t, api.LoginHandler, `{"email":"a@b.co","password":"pw","device_token":"aegis_dev_in"}`)

	assert.Equal(t, "mfa", resp["mfa_token"])
	assert.NotContains(t, resp, "device_token")
}

func TestVerifyTotpLoginHandler_ForwardsDeviceToken(t *testing.T) {
	m := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}
	m.On("VerifyTotpLogin", mock.Anything, &v1.VerifyTotpLoginRequest{MfaToken: "mfa", Code: "123456", DeviceToken: "aegis_dev_in"}).
		Return(&v1.VerifyTotpLoginResponse{AccessToken: "acc", RefreshToken: "ref", DeviceToken: "aegis_dev_out"}, nil)

	resp := runDeviceTokenHandler(t, api.VerifyTotpLoginHandler, `{"mfa_token":"mfa","code":"123456","device_token":"aegis_dev_in"}`)

	assert.Equal(t, "acc", resp["access_token"])
	assert.Equal(t, "aegis_dev_out", resp["device_token"])
	m.AssertExpectations(t)
}

func TestVerifyTotpLoginHandler_DeviceTokenOmittedWhenEmpty(t *testing.T) {
	m := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}
	m.On("VerifyTotpLogin", mock.Anything, &v1.VerifyTotpLoginRequest{MfaToken: "mfa", Code: "123456"}).
		Return(&v1.VerifyTotpLoginResponse{AccessToken: "acc", RefreshToken: "ref"}, nil)

	resp := runDeviceTokenHandler(t, api.VerifyTotpLoginHandler, `{"mfa_token":"mfa","code":"123456"}`)

	assert.NotContains(t, resp, "device_token")
}

func TestFinishPasskeyLoginHandler_ForwardsDeviceToken(t *testing.T) {
	m := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}
	m.On("FinishPasskeyLogin", mock.Anything, &v1.FinishPasskeyLoginRequest{ChallengeId: "c1", CredentialJson: `{"id":"cred"}`, DeviceToken: "aegis_dev_in"}).
		Return(&v1.FinishPasskeyLoginResponse{AccessToken: "acc", RefreshToken: "ref", DeviceToken: "aegis_dev_out"}, nil)

	resp := runDeviceTokenHandler(t, api.FinishPasskeyLoginHandler, `{"challenge_id":"c1","credential":{"id":"cred"},"device_token":"aegis_dev_in"}`)

	assert.Equal(t, "acc", resp["access_token"])
	assert.Equal(t, "aegis_dev_out", resp["device_token"])
	m.AssertExpectations(t)
}

func TestFinishPasskeyLoginHandler_DeviceTokenOmittedWhenEmpty(t *testing.T) {
	m := new(MockAuthServiceClient)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}
	m.On("FinishPasskeyLogin", mock.Anything, &v1.FinishPasskeyLoginRequest{ChallengeId: "c1", CredentialJson: `{"id":"cred"}`}).
		Return(&v1.FinishPasskeyLoginResponse{AccessToken: "acc", RefreshToken: "ref"}, nil)

	resp := runDeviceTokenHandler(t, api.FinishPasskeyLoginHandler, `{"challenge_id":"c1","credential":{"id":"cred"}}`)

	assert.NotContains(t, resp, "device_token")
}
