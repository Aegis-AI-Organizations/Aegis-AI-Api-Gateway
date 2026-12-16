package agrpc_test

import (
	"testing"

	v2 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
)

func TestWorkspaceProtoContract(t *testing.T) {
	if (&v2.RegisterRequest{Email: "ada@example.com"}).GetEmail() != "ada@example.com" {
		t.Fatal("registration email missing")
	}
	if (&v2.SwitchWorkspaceRequest{WorkspaceId: "workspace-1"}).GetWorkspaceId() != "workspace-1" {
		t.Fatal("workspace selection missing")
	}
	if (&v2.GetMeResponse{WorkspaceVisibility: "private"}).GetWorkspaceVisibility() != "private" {
		t.Fatal("workspace visibility missing")
	}
	if (&v2.CreateWorkspaceRequest{Visibility: "shared"}).GetVisibility() != "shared" {
		t.Fatal("workspace creation missing")
	}
	if (&v2.AcceptWorkspaceInvitationRequest{InvitationToken: "invitation"}).GetInvitationToken() != "invitation" {
		t.Fatal("invitation acceptance missing")
	}
}
