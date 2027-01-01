package middleware

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/db"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

// AuthMiddleware validates the JWT token and injects claims into context.
func AuthMiddleware() gin.HandlerFunc {
	return NewAuthMiddleware(nil)
}

// NewAuthMiddleware is AuthMiddleware with stream-ticket support backed by rdb.
func NewAuthMiddleware(rdb *db.RedisClient) gin.HandlerFunc {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		fmt.Println("ERROR: JWT_SECRET not set in environment. All authenticated requests will fail.")
		return func(c *gin.Context) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Authentication service misconfigured"})
			c.Abort()
		}
	}

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		tokenString := ""

		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = parts[1]
			}
		}
		if tokenString == "" {
			if ticket := c.Query("ticket"); ticket != "" || c.Request.URL.Query().Has("ticket") {
				if !isStreamRoute(c.FullPath()) {
					c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication token is required"})
					c.Abort()
					return
				}
				stored, err := consumeStreamTicket(c.Request.Context(), rdb, ticket)
				if err != nil {
					if errors.Is(err, redis.Nil) {
						c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired ticket"})
					} else {
						log.Printf("stream ticket lookup failed: %v", err)
						c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Ticket service unavailable"})
					}
					c.Abort()
					return
				}
				tokenString = stored
			} else {
				tokenString = c.Query("token")
			}
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication token is required (header or query param)"})
			c.Abort()
			return
		}

		claims := jwt.MapClaims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		userID, ok1 := claims["sub"].(string)
		workspaceID, ok2 := claims["workspace_id"].(string)
		role, ok3 := claims["role"].(string)

		if !ok1 || !ok2 || !ok3 || userID == "" || workspaceID == "" || role == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token missing required identity claims"})
			c.Abort()
			return
		}

		c.Set(string(types.UserIDKey), userID)
		c.Set(string(types.WorkspaceIDKey), workspaceID)
		c.Set(string(types.RoleKey), role)
		c.Set(string(types.TokenKey), tokenString)

		ctx := c.Request.Context()
		ctx = context.WithValue(ctx, types.UserIDKey, userID)
		ctx = context.WithValue(ctx, types.WorkspaceIDKey, workspaceID)
		ctx = context.WithValue(ctx, types.RoleKey, role)
		ctx = context.WithValue(ctx, types.TokenKey, tokenString)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// RequirePermission validates that the current user (authenticated) has the necessary scope.
func RequirePermission(requiredScope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleValue, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		role, ok := roleValue.(string)
		if !ok || role == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid role in identity"})
			c.Abort()
			return
		}

		if !HasScope(types.UserRole(role), requiredScope) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Forbidden: missing required permission",
				"scope": requiredScope,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyRole restricts a route to an explicit set of roles.
func RequireAnyRole(allowedRoles ...types.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleValue, exists := c.Get(string(types.RoleKey))
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		role, ok := roleValue.(string)
		if !ok || role == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid role in identity"})
			c.Abort()
			return
		}

		for _, allowedRole := range allowedRoles {
			if types.UserRole(role) == allowedRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden for this role"})
		c.Abort()
	}
}
