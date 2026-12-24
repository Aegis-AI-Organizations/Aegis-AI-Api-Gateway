package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func clientIP(t *testing.T, remoteAddr string) string {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	assert.NoError(t, api.ConfigureTrustedProxies(r))
	var got string
	r.GET("/ip", func(c *gin.Context) { got = c.ClientIP() })
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = remoteAddr
	req.Header.Set("X-Forwarded-For", "6.6.6.6")
	req.Header.Set("X-Real-IP", "6.6.6.6")
	r.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

func TestTrustedProxies_DefaultIgnoresForwardedHeaders(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "")
	assert.Equal(t, "203.0.113.9", clientIP(t, "203.0.113.9:1234"))
}

func TestTrustedProxies_HonoursHeadersOnlyFromConfiguredProxy(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 192.168.1.1")
	assert.Equal(t, "6.6.6.6", clientIP(t, "10.1.2.3:1234"))
	assert.Equal(t, "203.0.113.9", clientIP(t, "203.0.113.9:1234"))
}
