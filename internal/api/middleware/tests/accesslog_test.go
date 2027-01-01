package middleware_test

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestAccessLogger_MasksSecrets(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	r := gin.New()
	r.Use(middleware.AccessLogger(&buf))
	ok := func(c *gin.Context) { c.Status(200) }
	r.GET("/api/scans/stream", ok)
	r.GET("/api/scans/:id/stream", ok)
	r.GET("/api/other", ok)

	for _, target := range []string{
		"/api/scans/stream?ticket=aegis_sse_SECRET1&x=1",
		"/api/scans/7/stream?token=JWTSECRET2",
		"/api/other?token=JWTSECRET3&ticket=SECRET4&keep=yes",
	} {
		req, _ := http.NewRequest("GET", target, nil)
		r.ServeHTTP(httptest.NewRecorder(), req)
	}
	out := buf.String()
	for _, s := range []string{"SECRET1", "JWTSECRET2", "JWTSECRET3", "SECRET4", "ticket=", "token=", "x=1"} {
		assert.NotContains(t, out, s)
	}
	assert.Contains(t, out, "/api/scans/stream")
	assert.Contains(t, out, "/api/scans/7/stream")
	assert.Contains(t, out, "keep=yes")
}

func TestRecovery_DoesNotLeakQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	r := gin.New()
	r.Use(middleware.SafeRecovery(&buf))
	r.GET("/api/scans/stream", func(c *gin.Context) { panic("boom") })
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/scans/stream?ticket=SECRET", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, 500, w.Code)
	assert.NotContains(t, buf.String(), "SECRET")
	assert.NotContains(t, buf.String(), "goroutine")
	assert.Contains(t, buf.String(), "panic recovered")
}

func TestRecovery_PanicValueNotRawAndCapped(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	r := gin.New()
	r.Use(middleware.SafeRecovery(&buf))
	r.GET("/x", func(c *gin.Context) { panic("user-input-" + strings.Repeat("A", 1000)) })
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/x", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, 500, w.Code)
	assert.Contains(t, buf.String(), "string")
	assert.Less(t, len(buf.String()), 400)
}

func TestRecovery_ErrAbortHandlerIsQuiet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	r := gin.New()
	r.Use(middleware.SafeRecovery(&buf))
	r.GET("/x", func(c *gin.Context) { panic(http.ErrAbortHandler) })
	req, _ := http.NewRequest("GET", "/x", nil)
	assert.NotPanics(t, func() { r.ServeHTTP(httptest.NewRecorder(), req) })
	assert.Empty(t, buf.String())
}

func TestRecovery_BrokenPipeIsQuiet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	r := gin.New()
	r.Use(middleware.SafeRecovery(&buf))
	r.GET("/x", func(c *gin.Context) {
		panic(&net.OpError{Op: "write", Err: os.NewSyscallError("write", syscall.EPIPE)})
	})
	req, _ := http.NewRequest("GET", "/x", nil)
	assert.NotPanics(t, func() { r.ServeHTTP(httptest.NewRecorder(), req) })
	assert.Empty(t, buf.String())
}
