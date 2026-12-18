package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	v2 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/middleware"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type profileLookup func(context.Context) (*v2.GetMeResponse, error)

func (f profileLookup) GetMe(ctx context.Context) (*v2.GetMeResponse, error) { return f(ctx) }

func TestWorkspaceRoleUsesCurrentMembership(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	gin.SetMode(gin.TestMode)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "u1", "workspace_id": "c1", "role": "owner",
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		me   *v2.GetMeResponse
		err  error
		want int
	}{
		{"downgraded", &v2.GetMeResponse{Id: "u1", WorkspaceId: "c1", Role: "viewer"}, nil, http.StatusForbidden},
		{"removed", nil, status.Error(codes.Unauthenticated, "membership removed"), http.StatusUnauthorized},
		{"wrong workspace", &v2.GetMeResponse{Id: "u1", WorkspaceId: "c2", Role: "owner"}, nil, http.StatusUnauthorized},
		{"owner", &v2.GetMeResponse{Id: "u1", WorkspaceId: "c1", Role: "owner"}, nil, http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(middleware.AuthMiddleware(), middleware.ResolveWorkspaceRole(profileLookup(func(ctx context.Context) (*v2.GetMeResponse, error) {
				if ctx.Value(types.UserIDKey) != "u1" || ctx.Value(types.WorkspaceIDKey) != "c1" {
					t.Error("identity missing from gRPC context")
				}
				return tt.me, tt.err
			})))
			r.GET("/", middleware.RequireAnyRole(types.RoleOwner), middleware.RequirePermission(middleware.ScopeBillingRead), func(c *gin.Context) {
				if c.Request.Context().Value(types.RoleKey) != "owner" {
					t.Error("gRPC role not refreshed")
				}
				c.Status(http.StatusOK)
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}
