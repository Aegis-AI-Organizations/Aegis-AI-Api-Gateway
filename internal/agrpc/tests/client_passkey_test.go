package agrpc_test

import (
	"context"
	"testing"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestClient_Passkey_NotInitialized(t *testing.T) {
	client := &agrpc.Client{}
	ctx := context.Background()

	_, err := client.StartPasskeyRegistration(ctx, "pw")
	assert.ErrorContains(t, err, "not initialized")
	_, err = client.FinishPasskeyRegistration(ctx, "{}", "n")
	assert.ErrorContains(t, err, "not initialized")
	_, err = client.ListPasskeys(ctx)
	assert.ErrorContains(t, err, "not initialized")
	_, err = client.DeletePasskey(ctx, "id", "pw")
	assert.ErrorContains(t, err, "not initialized")
	_, err = client.StartPasskeyLogin(ctx, "")
	assert.ErrorContains(t, err, "not initialized")
	_, err = client.FinishPasskeyLogin(ctx, "c", "{}", "1.2.3.4", "ua", "")
	assert.ErrorContains(t, err, "not initialized")
}

func TestClient_Passkey_Passthrough(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	client := &agrpc.Client{AuthService: mockAuth}
	ctx := context.Background()

	mockAuth.On("StartPasskeyRegistration", mock.Anything, &v1.StartPasskeyRegistrationRequest{Password: "pw"}).
		Return(&v1.StartPasskeyRegistrationResponse{OptionsJson: "{}"}, nil)
	r1, err := client.StartPasskeyRegistration(ctx, "pw")
	assert.NoError(t, err)
	assert.Equal(t, "{}", r1.OptionsJson)

	mockAuth.On("FinishPasskeyRegistration", mock.Anything, &v1.FinishPasskeyRegistrationRequest{CredentialJson: "{\"a\":1}", Name: "n"}).
		Return(&v1.FinishPasskeyRegistrationResponse{RecoveryCodes: []string{"x"}}, nil)
	r2, err := client.FinishPasskeyRegistration(ctx, "{\"a\":1}", "n")
	assert.NoError(t, err)
	assert.Equal(t, []string{"x"}, r2.RecoveryCodes)

	mockAuth.On("ListPasskeys", mock.Anything, &v1.ListPasskeysRequest{}).
		Return(&v1.ListPasskeysResponse{Passkeys: []*v1.PasskeyInfo{{Id: "p1"}}}, nil)
	r3, err := client.ListPasskeys(ctx)
	assert.NoError(t, err)
	assert.Len(t, r3.Passkeys, 1)

	mockAuth.On("DeletePasskey", mock.Anything, &v1.DeletePasskeyRequest{Id: "p1", Password: "pw"}).
		Return(&v1.DeletePasskeyResponse{Success: true}, nil)
	r4, err := client.DeletePasskey(ctx, "p1", "pw")
	assert.NoError(t, err)
	assert.True(t, r4.Success)

	mockAuth.On("StartPasskeyLogin", mock.Anything, &v1.StartPasskeyLoginRequest{MfaToken: "m"}).
		Return(&v1.StartPasskeyLoginResponse{ChallengeId: "c", OptionsJson: "{}"}, nil)
	r5, err := client.StartPasskeyLogin(ctx, "m")
	assert.NoError(t, err)
	assert.Equal(t, "c", r5.ChallengeId)

	mockAuth.On("FinishPasskeyLogin", mock.Anything, &v1.FinishPasskeyLoginRequest{ChallengeId: "c", CredentialJson: "{}"}).
		Return(&v1.FinishPasskeyLoginResponse{AccessToken: "a", RefreshToken: "r"}, nil)
	r6, err := client.FinishPasskeyLogin(ctx, "c", "{}", "1.2.3.4", "ua", "")
	assert.NoError(t, err)
	assert.Equal(t, "a", r6.AccessToken)
}
