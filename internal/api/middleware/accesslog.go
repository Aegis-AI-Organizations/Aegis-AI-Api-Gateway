package middleware

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// sanitizedRequestURI never exposes credentials: stream routes lose their whole
// query string, other routes have ticket/token values removed.
func sanitizedRequestURI(r *http.Request) string {
	path := r.URL.Path
	raw := r.URL.RawQuery
	if raw == "" || strings.HasSuffix(path, "/stream") {
		return path
	}
	q, err := url.ParseQuery(raw)
	if err != nil {
		return path
	}
	q.Del("ticket")
	q.Del("token")
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

// AccessLogger writes one access-log line per request without credentials in the URL.
func AccessLogger(out io.Writer) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		uri := sanitizedRequestURI(c.Request)
		c.Next()
		_, _ = fmt.Fprintf(out, "[GIN] %s | %3d | %13v | %15s | %-7s %q\n",
			start.Format("2006/01/02 - 15:04:05"),
			c.Writer.Status(), time.Since(start), c.ClientIP(), c.Request.Method, uri)
	}
}

const maxPanicValueLen = 200

// SafeRecovery recovers from panics and logs the panic type, a length-capped value and a
// credential-free URI. It never dumps the request and prints no stack trace. Broken pipe,
// connection reset and http.ErrAbortHandler are handled silently by gin before reaching here.
func SafeRecovery(out io.Writer) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		val := fmt.Sprintf("%v", recovered)
		if len(val) > maxPanicValueLen {
			val = val[:maxPanicValueLen] + "..."
		}
		_, _ = fmt.Fprintf(out, "[Recovery] panic recovered: %T %q | %s %q\n",
			recovered, val, c.Request.Method, sanitizedRequestURI(c.Request))
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}
