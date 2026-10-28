package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newCORSTestRouter(production bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(CORS("https://dev1.seanpe.io, https://poker-drills.seanpe.io", production))
	router.GET("/api/v1/poker/packs", func(c *gin.Context) { c.Status(http.StatusOK) })
	return router
}

func TestCORS(t *testing.T) {
	tests := []struct {
		name        string
		production  bool
		method      string
		origin      string
		preflight   bool
		wantStatus  int
		wantAllowed bool
	}{
		{"listed origin, GET", true, http.MethodGet, "https://poker-drills.seanpe.io", false, http.StatusOK, true},
		{"listed origin, preflight", true, http.MethodOptions, "https://dev1.seanpe.io", true, http.StatusNoContent, true},
		{"unlisted origin gets no CORS headers", true, http.MethodGet, "https://evil.example", false, http.StatusOK, false},
		{"lookalike origin is not listed", true, http.MethodGet, "https://dev1.seanpe.io.evil.example", false, http.StatusOK, false},
		{"localhost is refused in production", true, http.MethodGet, "http://localhost:5000", false, http.StatusOK, false},
		{"localhost is allowed outside production", false, http.MethodGet, "http://localhost:5000", false, http.StatusOK, true},
		{"localhost over https isn't the dev exception", false, http.MethodGet, "https://localhost:5000", false, http.StatusOK, false},
		{"no Origin: not a CORS request", true, http.MethodGet, "", false, http.StatusOK, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/v1/poker/packs", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.preflight {
				req.Header.Set("Access-Control-Request-Method", "GET")
				req.Header.Set("Access-Control-Request-Headers", "if-none-match")
			}
			rec := httptest.NewRecorder()
			newCORSTestRouter(tt.production).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status: got %d, want %d", rec.Code, tt.wantStatus)
			}
			gotOrigin := rec.Header().Get("Access-Control-Allow-Origin")
			if tt.wantAllowed && gotOrigin != tt.origin {
				t.Errorf("Access-Control-Allow-Origin: got %q, want %q", gotOrigin, tt.origin)
			}
			if !tt.wantAllowed && gotOrigin != "" {
				t.Errorf("Access-Control-Allow-Origin: got %q, want none", gotOrigin)
			}
			if tt.wantAllowed && rec.Header().Get("Access-Control-Expose-Headers") != "ETag" {
				t.Errorf("ETag isn't exposed, so the app can't read it")
			}
			if tt.preflight && rec.Header().Get("Access-Control-Allow-Headers") != "If-None-Match" {
				t.Errorf("preflight doesn't allow If-None-Match")
			}
			if tt.origin != "" && rec.Header().Get("Vary") != "Origin" {
				t.Errorf("Vary: Origin is missing, so a cache could serve one origin's headers to another")
			}
		})
	}
}
