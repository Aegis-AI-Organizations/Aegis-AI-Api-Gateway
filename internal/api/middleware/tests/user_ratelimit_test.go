package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/middleware"
	db_internal "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"
)

func userLimitRouter(rdb *db_internal.RedisClient, user string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if user != "" {
			c.Set("user_id", user)
		}
	})
	r.POST("/t", middleware.UserRateLimiter(rdb, "stream-ticket", 20), func(c *gin.Context) { c.Status(200) })
	return r
}

func post(r *gin.Engine) int {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/t", nil)
	r.ServeHTTP(w, req)
	return w.Code
}

func TestUserRateLimiter_AllowsUnderLimitAndSetsExpiry(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := userLimitRouter(&db_internal.RedisClient{Client: client}, "u1")
	mock.ExpectIncr("ratelimit:user:stream-ticket:u1").SetVal(1)
	mock.ExpectExpire("ratelimit:user:stream-ticket:u1", 60_000_000_000).SetVal(true)
	assert.Equal(t, 200, post(r))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRateLimiter_BlocksOverLimit(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := userLimitRouter(&db_internal.RedisClient{Client: client}, "u1")
	mock.ExpectIncr("ratelimit:user:stream-ticket:u1").SetVal(21)
	mock.ExpectTTL("ratelimit:user:stream-ticket:u1").SetVal(30_000_000_000)
	assert.Equal(t, http.StatusTooManyRequests, post(r))
}

func TestUserRateLimiter_PerUserKey(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := userLimitRouter(&db_internal.RedisClient{Client: client}, "u2")
	mock.ExpectIncr("ratelimit:user:stream-ticket:u2").SetVal(5)
	assert.Equal(t, 200, post(r))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRateLimiter_FailsOpenOnRedisError(t *testing.T) {
	client, mock := redismock.NewClientMock()
	r := userLimitRouter(&db_internal.RedisClient{Client: client}, "u1")
	mock.ExpectIncr("ratelimit:user:stream-ticket:u1").SetErr(assert.AnError)
	assert.Equal(t, 200, post(r))
}

func TestUserRateLimiter_NoRedisOrNoUserPassesThrough(t *testing.T) {
	assert.Equal(t, 200, post(userLimitRouter(nil, "u1")))
	client, _ := redismock.NewClientMock()
	assert.Equal(t, 200, post(userLimitRouter(&db_internal.RedisClient{Client: client}, "")))
}
