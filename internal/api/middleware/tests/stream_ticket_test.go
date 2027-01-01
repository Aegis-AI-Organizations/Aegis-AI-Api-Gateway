package middleware_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/middleware"
	db_internal "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redismock/v9"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

const ticketSecret = "ticket-test-secret"

func signToken(t *testing.T, sub string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":          sub,
		"workspace_id": "w1",
		"role":         "admin",
		"exp":          time.Now().Add(time.Hour).Unix(),
	})
	s, err := tok.SignedString([]byte(ticketSecret))
	assert.NoError(t, err)
	return s
}

func ticketKey(ticket string) string {
	sum := sha256.Sum256([]byte(ticket))
	return "sse_ticket:" + hex.EncodeToString(sum[:])
}

func ticketRouter(rdb *db_internal.RedisClient) *gin.Engine {
	_ = os.Setenv("JWT_SECRET", ticketSecret)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")
	auth := api.Group("/")
	auth.Use(middleware.NewAuthMiddleware(rdb))
	h := func(c *gin.Context) {
		c.JSON(200, gin.H{"user": c.GetString("user_id"), "token": c.GetString("token")})
	}
	auth.GET("/scans/stream", h)
	auth.GET("/scans/:id/stream", h)
	auth.GET("/admin/teams/stream", h)
	auth.GET("/auth/me", h)
	return r
}

func doGet(r *gin.Engine, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", target, nil)
	r.ServeHTTP(w, req)
	return w
}

func TestIssueStreamTicket_StoresHashedWithTTL(t *testing.T) {
	client, mock := redismock.NewClientMock()
	rdb := &db_internal.RedisClient{Client: client}
	access := signToken(t, "u1")

	mock.Regexp().ExpectSet(`^sse_ticket:[0-9a-f]{64}$`, access, middleware.StreamTicketTTL).SetVal("OK")

	ticket, err := middleware.IssueStreamTicket(t.Context(), rdb, access)
	assert.NoError(t, err)
	assert.True(t, strings.HasPrefix(ticket, "aegis_sse_"))
	assert.GreaterOrEqual(t, len(ticket), len("aegis_sse_")+43)
	assert.NotContains(t, ticketKey(ticket), ticket)
	assert.Equal(t, 30*time.Second, middleware.StreamTicketTTL)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestIssueStreamTicket_Unique(t *testing.T) {
	client, mock := redismock.NewClientMock()
	rdb := &db_internal.RedisClient{Client: client}
	mock.Regexp().ExpectSet(`^sse_ticket:`, "a", middleware.StreamTicketTTL).SetVal("OK")
	mock.Regexp().ExpectSet(`^sse_ticket:`, "a", middleware.StreamTicketTTL).SetVal("OK")
	t1, _ := middleware.IssueStreamTicket(t.Context(), rdb, "a")
	t2, _ := middleware.IssueStreamTicket(t.Context(), rdb, "a")
	assert.NotEqual(t, t1, t2)
}

func TestTicketAuth_StreamRoutesAccepted(t *testing.T) {
	for _, path := range []string{"/api/scans/stream", "/api/scans/42/stream", "/api/admin/teams/stream"} {
		client, mock := redismock.NewClientMock()
		r := ticketRouter(&db_internal.RedisClient{Client: client})
		access := signToken(t, "u1")
		mock.ExpectGetDel(ticketKey("aegis_sse_abc")).SetVal(access)

		w := doGet(r, path+"?ticket=aegis_sse_abc")
		assert.Equal(t, 200, w.Code, path)
		assert.Contains(t, w.Body.String(), `"user":"u1"`)
		assert.Contains(t, w.Body.String(), access)
		assert.NoError(t, mock.ExpectationsWereMet())
	}
}

func TestTicketAuth_SingleUse(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := ticketRouter(&db_internal.RedisClient{Client: client})
	mock.ExpectGetDel(ticketKey("aegis_sse_abc")).SetVal(signToken(t, "u1"))
	mock.ExpectGetDel(ticketKey("aegis_sse_abc")).RedisNil()

	assert.Equal(t, 200, doGet(r, "/api/scans/stream?ticket=aegis_sse_abc").Code)
	assert.Equal(t, 401, doGet(r, "/api/scans/stream?ticket=aegis_sse_abc").Code)
}

func TestTicketAuth_ExpiredOrUnknown(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := ticketRouter(&db_internal.RedisClient{Client: client})
	mock.ExpectGetDel(ticketKey("aegis_sse_gone")).RedisNil()
	assert.Equal(t, 401, doGet(r, "/api/scans/stream?ticket=aegis_sse_gone").Code)
}

func TestTicketAuth_WrongRouteRefused(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := ticketRouter(&db_internal.RedisClient{Client: client})
	// No Redis call expected: the ticket must not even be consumed.
	assert.Equal(t, 401, doGet(r, "/api/auth/me?ticket=aegis_sse_abc").Code)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTicketAuth_AbsentOrEmptyTicket(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := ticketRouter(&db_internal.RedisClient{Client: client})
	assert.Equal(t, 401, doGet(r, "/api/scans/stream").Code)
	assert.Equal(t, 401, doGet(r, "/api/scans/stream?ticket=").Code)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTicketAuth_RedisErrorIs503(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := ticketRouter(&db_internal.RedisClient{Client: client})
	mock.ExpectGetDel(ticketKey("aegis_sse_abc")).SetErr(errors.New("redis down"))
	w := doGet(r, "/api/scans/stream?ticket=aegis_sse_abc")
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.NotContains(t, w.Body.String(), "redis down")
}

func TestTicketAuth_StoredTokenInvalid(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := ticketRouter(&db_internal.RedisClient{Client: client})
	mock.ExpectGetDel(ticketKey("aegis_sse_abc")).SetVal("not-a-jwt")
	assert.Equal(t, 401, doGet(r, "/api/scans/stream?ticket=aegis_sse_abc").Code)
}

func TestTicketAuth_InvalidTicketDoesNotFallBackToToken(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := ticketRouter(&db_internal.RedisClient{Client: client})
	mock.ExpectGetDel(ticketKey("aegis_sse_bad")).RedisNil()
	w := doGet(r, "/api/scans/stream?ticket=aegis_sse_bad&token="+signToken(t, "u1"))
	assert.Equal(t, 401, w.Code)
}

func TestTicketAuth_NoRedis(t *testing.T) {
	r := ticketRouter(nil)
	assert.Equal(t, 503, doGet(r, "/api/scans/stream?ticket=aegis_sse_abc").Code)
}

func TestTicketAuth_HeaderAuthUnchanged(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := ticketRouter(&db_internal.RedisClient{Client: client})
	for _, path := range []string{"/api/scans/stream", "/api/auth/me"} {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer "+signToken(t, "u2"))
		r.ServeHTTP(w, req)
		assert.Equal(t, 200, w.Code, path)
		assert.Contains(t, w.Body.String(), `"user":"u2"`)
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTicketAuth_LegacyTokenQueryStillWorks(t *testing.T) {
	r := ticketRouter(nil)
	assert.Equal(t, 200, doGet(r, "/api/scans/stream?token="+signToken(t, "u3")).Code)
}
