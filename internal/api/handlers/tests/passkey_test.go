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
	"google.golang.org/protobuf/types/known/timestamppb"
)

func runPasskey(h func(*gin.Context), method, path, body string, params gin.Params) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(method, path, bytes.NewBufferString(body))
	c.Params = params
	h(c)
	return w
}

func newPasskeyAPI() (*handlers.API, *MockAuthServiceClient) {
	m := new(MockAuthServiceClient)
	return &handlers.API{GRPCClient: &agrpc.Client{AuthService: m}}, m
}

func TestPasskeyRegisterStart(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("StartPasskeyRegistration", mock.Anything, &v1.StartPasskeyRegistrationRequest{Password: "pw"}).
		Return(&v1.StartPasskeyRegistrationResponse{OptionsJson: `{"challenge":"abc","rp":{"id":"x"}}`}, nil)

	w := runPasskey(api.StartPasskeyRegistrationHandler, "POST", "/x", `{"password":"pw"}`, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	opts, ok := resp["options"].(map[string]any)
	require.True(t, ok, "options must be a JSON object")
	assert.Equal(t, "abc", opts["challenge"])
}

func TestPasskeyRegisterStart_MissingPassword(t *testing.T) {
	api, m := newPasskeyAPI()
	w := runPasskey(api.StartPasskeyRegistrationHandler, "POST", "/x", `{}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	m.AssertNotCalled(t, "StartPasskeyRegistration", mock.Anything, mock.Anything)
}

func TestPasskeyRegisterFinish(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("FinishPasskeyRegistration", mock.Anything, &v1.FinishPasskeyRegistrationRequest{CredentialJson: `{"id":"cred","type":"public-key"}`, Name: "Laptop"}).
		Return(&v1.FinishPasskeyRegistrationResponse{
			Passkey:       &v1.PasskeyInfo{Id: "p1", Name: "Laptop", CreatedAt: timestamppb.Now()},
			RecoveryCodes: []string{"AAAA-BBBB"},
		}, nil)

	w := runPasskey(api.FinishPasskeyRegistrationHandler, "POST", "/x", `{"credential":{"id":"cred","type":"public-key"},"name":"Laptop"}`, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "p1", resp["passkey"].(map[string]any)["id"])
	assert.Equal(t, []any{"AAAA-BBBB"}, resp["recovery_codes"])
}

func TestPasskeyRegisterFinish_Invalid(t *testing.T) {
	api, m := newPasskeyAPI()
	for _, body := range []string{`{}`, `{"name":"n"}`, `{"credential":{"a":1}}`, `{"credential":"str","name":"n"}`} {
		w := runPasskey(api.FinishPasskeyRegistrationHandler, "POST", "/x", body, nil)
		assert.Equal(t, http.StatusBadRequest, w.Code, body)
	}
	m.AssertNotCalled(t, "FinishPasskeyRegistration", mock.Anything, mock.Anything)
}

func TestListPasskeys(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("ListPasskeys", mock.Anything, &v1.ListPasskeysRequest{}).
		Return(&v1.ListPasskeysResponse{Passkeys: []*v1.PasskeyInfo{{Id: "p1", Name: "n"}}}, nil)

	w := runPasskey(api.ListPasskeysHandler, "GET", "/x", "", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp["passkeys"], 1)
}

func TestDeletePasskey(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("DeletePasskey", mock.Anything, &v1.DeletePasskeyRequest{Id: "p1", Password: "pw"}).
		Return(&v1.DeletePasskeyResponse{Success: true}, nil)

	w := runPasskey(api.DeletePasskeyHandler, "DELETE", "/x", `{"password":"pw"}`, gin.Params{{Key: "id", Value: "p1"}})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, true, resp["success"])
}

func TestDeletePasskey_MissingPassword(t *testing.T) {
	api, m := newPasskeyAPI()
	w := runPasskey(api.DeletePasskeyHandler, "DELETE", "/x", `{}`, gin.Params{{Key: "id", Value: "p1"}})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	m.AssertNotCalled(t, "DeletePasskey", mock.Anything, mock.Anything)
}

func TestPasskeyLoginStart(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("StartPasskeyLogin", mock.Anything, &v1.StartPasskeyLoginRequest{MfaToken: "mfa"}).
		Return(&v1.StartPasskeyLoginResponse{ChallengeId: "c1", OptionsJson: `{"challenge":"zz"}`}, nil)

	w := runPasskey(api.StartPasskeyLoginHandler, "POST", "/x", `{"mfa_token":"mfa"}`, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "c1", resp["challenge_id"])
	assert.Equal(t, "zz", resp["options"].(map[string]any)["challenge"])
}

func TestPasskeyLoginStart_PasswordlessEmptyBody(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("StartPasskeyLogin", mock.Anything, &v1.StartPasskeyLoginRequest{}).
		Return(&v1.StartPasskeyLoginResponse{ChallengeId: "c1", OptionsJson: `{}`}, nil)

	w := runPasskey(api.StartPasskeyLoginHandler, "POST", "/x", ``, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	m.AssertExpectations(t)
}

func TestPasskeyLoginFinish(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("FinishPasskeyLogin", mock.Anything, &v1.FinishPasskeyLoginRequest{ChallengeId: "c1", CredentialJson: `{"id":"cred"}`}).
		Return(&v1.FinishPasskeyLoginResponse{AccessToken: "acc", RefreshToken: "ref"}, nil)

	w := runPasskey(api.FinishPasskeyLoginHandler, "POST", "/x", `{"challenge_id":"c1","credential":{"id":"cred"}}`, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "acc", resp["access_token"])
	assert.NotContains(t, resp, "refresh_token")
	assert.Contains(t, w.Header().Get("Set-Cookie"), "refresh_token=ref")
}

func TestPasskeyLoginFinish_Invalid(t *testing.T) {
	api, m := newPasskeyAPI()
	for _, body := range []string{`{}`, `{"challenge_id":"c"}`, `{"credential":{"a":1}}`, `{"challenge_id":"c","credential":"s"}`} {
		w := runPasskey(api.FinishPasskeyLoginHandler, "POST", "/x", body, nil)
		assert.Equal(t, http.StatusBadRequest, w.Code, body)
	}
	m.AssertNotCalled(t, "FinishPasskeyLogin", mock.Anything, mock.Anything)
}

func TestPasskeyErrorMapping(t *testing.T) {
	cases := map[codes.Code]int{
		codes.Unauthenticated:   http.StatusUnauthorized,
		codes.InvalidArgument:   http.StatusBadRequest,
		codes.NotFound:          http.StatusNotFound,
		codes.Unavailable:       http.StatusServiceUnavailable,
		codes.ResourceExhausted: http.StatusTooManyRequests,
		codes.Internal:          http.StatusServiceUnavailable,
		codes.PermissionDenied:  http.StatusForbidden,
	}
	for code, want := range cases {
		api, m := newPasskeyAPI()
		m.On("FinishPasskeyLogin", mock.Anything, mock.Anything).Return(nil, status.Error(code, "secret detail"))
		w := runPasskey(api.FinishPasskeyLoginHandler, "POST", "/x", `{"challenge_id":"c","credential":{"a":1}}`, nil)
		assert.Equal(t, want, w.Code, code.String())
		assert.NotContains(t, w.Body.String(), "secret detail")
	}
}

func TestLoginHandler_RelaysMfaMethods(t *testing.T) {
	api, m := newPasskeyAPI()
	m.On("Login", mock.Anything, mock.Anything).
		Return(&v1.LoginResponse{RequiresTotp: false, MfaToken: "tok", MfaMethods: []string{"passkey"}}, nil)

	w := runPasskey(api.LoginHandler, "POST", "/x", `{"email":"a@b.c","password":"pw"}`, nil)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, w.Header().Get("Set-Cookie"))
	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "tok", resp["mfa_token"])
	assert.Equal(t, []any{"passkey"}, resp["mfa_methods"])
	assert.Equal(t, false, resp["requires_totp"])
	assert.NotContains(t, resp, "access_token")
}
