package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api"
	"github.com/stretchr/testify/assert"
)

func TestActivityRouteRequiresAuth(t *testing.T) {
	r := api.NewRouter(&agrpc.Client{}, nil, nil)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/auth/activity", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
