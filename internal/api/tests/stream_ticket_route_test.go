package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"
)

func TestStreamTicketRoute_RequiresAuthAndRefusesNonStreamRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	client, mock := redismock.NewClientMock()
	r := api.NewRouter(&agrpc.Client{}, &db.RedisClient{Client: client}, nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/auth/stream-ticket", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/auth/me?ticket=aegis_sse_abc", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestStreamTicketRoute_StreamRoutesRecognisedByRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, path := range []string{"/api/scans/stream", "/api/scans/abc/stream", "/api/admin/teams/stream"} {
		client, mock := redismock.NewClientMock()
		r := api.NewRouter(&agrpc.Client{}, &db.RedisClient{Client: client}, nil)
		// Ticket is consumed (route recognised); unknown ticket -> 401 from the ticket path.
		mock.Regexp().ExpectGetDel(`^sse_ticket:`).RedisNil()
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", path+"?ticket=aegis_sse_none", nil)
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code, path)
		assert.NoError(t, mock.ExpectationsWereMet(), path)
	}
}
