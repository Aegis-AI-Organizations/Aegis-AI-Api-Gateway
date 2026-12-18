package middleware

import (
	"context"
	"net/http"
	"time"

	v2 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type profileLookup interface {
	GetMe(context.Context) (*v2.GetMeResponse, error)
}

// ResolveWorkspaceRole replaces tenant JWT claims with the current Brain membership.
func ResolveWorkspaceRole(lookup profileLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		me, err := lookup.GetMe(ctx)
		if err != nil {
			code := http.StatusServiceUnavailable
			if status.Code(err) == codes.Unauthenticated || status.Code(err) == codes.NotFound {
				code = http.StatusUnauthorized
			}
			c.JSON(code, gin.H{"error": "Unable to verify workspace membership"})
			c.Abort()
			return
		}
		if me == nil || me.GetId() != c.GetString(string(types.UserIDKey)) ||
			me.GetWorkspaceId() != c.GetString(string(types.WorkspaceIDKey)) || me.GetRole() == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid workspace membership"})
			c.Abort()
			return
		}
		c.Set(string(types.RoleKey), me.GetRole())
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), types.RoleKey, me.GetRole()))
		c.Next()
	}
}
