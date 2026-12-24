package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// sessionError maps a gRPC error from the session RPCs to an HTTP response.
func sessionError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	switch {
	case ok && st.Code() == codes.PermissionDenied:
		c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
	case ok && st.Code() == codes.InvalidArgument:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
	case ok && st.Code() == codes.Unauthenticated:
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Authentication service unavailable"})
	}
}

// ListSessionsHandler lists the current user's active sessions.
func (a *API) ListSessionsHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.ListSessions(ctx)
	if err != nil {
		sessionError(c, err)
		return
	}
	writeProto(c, resp)
}

// RevokeSessionHandler revokes one of the current user's sessions.
func (a *API) RevokeSessionHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.RevokeSession(ctx, c.Param("id"))
	if err != nil {
		sessionError(c, err)
		return
	}
	writeProto(c, resp)
}

// RevokeOtherSessionsHandler revokes all sessions except the current one.
func (a *API) RevokeOtherSessionsHandler(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := a.GRPCClient.RevokeOtherSessions(ctx)
	if err != nil {
		sessionError(c, err)
		return
	}
	writeProto(c, resp)
}

// writeProto serialises a protobuf message with every field present (zero
// values included), so clients never see missing keys like is_current/revoked_count.
func writeProto(c *gin.Context, m proto.Message) {
	b, err := protojson.MarshalOptions{EmitUnpopulated: true, UseProtoNames: true}.Marshal(m)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", b)
}
