package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// newTestRouter mounts the middleware the same way main.go does, over handlers that just return 200.
func newTestRouter(apiKey string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1", RequireAPIKeyForWrites(apiKey))
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	v1.GET("/things", ok)
	v1.POST("/things", ok)
	v1.PUT("/things/:id", ok)
	v1.DELETE("/things/:id", ok)
	return router
}

func TestRequireAPIKeyForWrites(t *testing.T) {
	tests := []struct {
		name       string
		serverKey  string
		method     string
		path       string
		sentKey    string
		wantStatus int
	}{
		{"read needs no key", "secret", http.MethodGet, "/api/v1/things", "", http.StatusOK},
		{"write without a key", "secret", http.MethodPost, "/api/v1/things", "", http.StatusUnauthorized},
		{"write with the wrong key", "secret", http.MethodDelete, "/api/v1/things/1", "nope", http.StatusUnauthorized},
		{"write with a prefix of the key", "secret", http.MethodPut, "/api/v1/things/1", "sec", http.StatusUnauthorized},
		{"write with the right key", "secret", http.MethodPut, "/api/v1/things/1", "secret", http.StatusOK},
		{"no server key refuses writes", "", http.MethodPost, "/api/v1/things", "", http.StatusServiceUnavailable},
		{"no server key refuses writes even with an empty header", "", http.MethodDelete, "/api/v1/things/1", "", http.StatusServiceUnavailable},
		{"no server key still serves reads", "", http.MethodGet, "/api/v1/things", "", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.sentKey != "" {
				req.Header.Set("X-API-Key", tt.sentKey)
			}
			rec := httptest.NewRecorder()

			newTestRouter(tt.serverKey).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("%s %s: got %d, want %d (body %s)", tt.method, tt.path, rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}
