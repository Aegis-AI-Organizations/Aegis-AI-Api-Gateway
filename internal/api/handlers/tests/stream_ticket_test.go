package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"
)

func TestStreamTicketHandler_Issues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	client, mock := redismock.NewClientMock()
	mock.Regexp().ExpectSet(`^sse_ticket:[0-9a-f]{64}$`, "access-jwt", 30_000_000_000).SetVal("OK")
	a := &handlers.API{Redis: &db.RedisClient{Client: client}}

	r := gin.New()
	r.POST("/t", func(c *gin.Context) { c.Set("token", "access-jwt") }, a.StreamTicketHandler)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/t", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	assert.Regexp(t, `"ticket":"aegis_sse_[A-Za-z0-9_-]+"`, w.Body.String())
	assert.Contains(t, w.Body.String(), `"expires_in":30`)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestStreamTicketHandler_NoRedis(t *testing.T) {
	gin.SetMode(gin.TestMode)
	a := &handlers.API{}
	r := gin.New()
	r.POST("/t", func(c *gin.Context) { c.Set("token", "x") }, a.StreamTicketHandler)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/t", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
