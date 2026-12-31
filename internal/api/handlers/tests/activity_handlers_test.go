package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	agrpc "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc"
	v1 "github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/agrpc/aegis/v2"
	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/api/handlers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func callActivity(t *testing.T, mockAuth *MockAuthServiceClient, query string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	api := &handlers.API{GRPCClient: &agrpc.Client{AuthService: mockAuth}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/auth/activity"+query, nil)
	api.ListMyActivityHandler(c)
	return w
}

func TestListMyActivityHandler_Success(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	ts := time.Date(2026, 12, 30, 10, 11, 12, 0, time.UTC)
	mockAuth.On("ListMyActivity", mock.Anything, &v1.ListMyActivityRequest{Limit: 5, Offset: 10}).
		Return(&v1.ListMyActivityResponse{
			Entries: []*v1.ActivityEntry{{Id: "a1", Action: "login.success", IpAddress: "1.2.3.4", Timestamp: timestamppb.New(ts), ActorIsMe: true}},
			Total:   11,
		}, nil)

	w := callActivity(t, mockAuth, "?limit=5&offset=10")

	assert.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Entries []map[string]any `json:"entries"`
		Total   int              `json:"total"`
	}
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, 11, body.Total)
	assert.Len(t, body.Entries, 1)
	e := body.Entries[0]
	assert.Equal(t, "a1", e["id"])
	assert.Equal(t, "login.success", e["action"])
	assert.Equal(t, "1.2.3.4", e["ip_address"])
	assert.Equal(t, "2026-12-30T10:11:12Z", e["timestamp"])
	assert.Equal(t, true, e["actor_is_me"])
	assert.Len(t, e, 5)
	mockAuth.AssertExpectations(t)
}

func TestListMyActivityHandler_EmptyAndDefaults(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	mockAuth.On("ListMyActivity", mock.Anything, &v1.ListMyActivityRequest{Limit: 20, Offset: 0}).
		Return(&v1.ListMyActivityResponse{}, nil)

	w := callActivity(t, mockAuth, "")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"entries":[]`)
	assert.Contains(t, w.Body.String(), `"total":0`)
	mockAuth.AssertExpectations(t)
}

func TestListMyActivityHandler_MissingTimestampAndIP(t *testing.T) {
	mockAuth := new(MockAuthServiceClient)
	mockAuth.On("ListMyActivity", mock.Anything, mock.Anything).
		Return(&v1.ListMyActivityResponse{Entries: []*v1.ActivityEntry{{Id: "a1", Action: "login.failed"}}, Total: 1}, nil)

	w := callActivity(t, mockAuth, "")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"ip_address":""`)
	assert.Contains(t, w.Body.String(), `"timestamp":""`)
	assert.Contains(t, w.Body.String(), `"actor_is_me":false`)
}

func TestListMyActivityHandler_BadParams(t *testing.T) {
	for _, q := range []string{"?limit=abc", "?offset=x", "?limit=-1", "?offset=-5", "?limit=1.5"} {
		mockAuth := new(MockAuthServiceClient)
		w := callActivity(t, mockAuth, q)
		assert.Equal(t, http.StatusBadRequest, w.Code, q)
		mockAuth.AssertNotCalled(t, "ListMyActivity", mock.Anything, mock.Anything)
	}
}

func TestListMyActivityHandler_ErrorMapping(t *testing.T) {
	cases := map[codes.Code]int{
		codes.Unauthenticated: http.StatusUnauthorized,
		codes.Internal:        http.StatusInternalServerError,
		codes.Unavailable:     http.StatusInternalServerError,
	}
	for code, want := range cases {
		mockAuth := new(MockAuthServiceClient)
		mockAuth.On("ListMyActivity", mock.Anything, mock.Anything).Return(nil, status.Error(code, "x"))
		w := callActivity(t, mockAuth, "")
		assert.Equal(t, want, w.Code, code.String())
	}
}
