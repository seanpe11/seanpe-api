package api

import (
	"crypto/subtle"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

var localhostOrigin = regexp.MustCompile(`^http://(localhost|127\.0\.0\.1)(:[0-9]+)?$`)

// CORS lets browsers on the listed origins read the public routes (the poker-trainer PWA).
// allowedOrigins is a comma-separated list of exact origins, e.g. "https://dev1.seanpe.io".
// Outside production, http://localhost on any port is allowed too, for local app dev.
//
// Only reads are allowed cross-origin: the browser app never writes, and can't hold the API key.
// Like the cors package in Express, but small enough to write out.
func CORS(allowedOrigins string, production bool) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, origin := range strings.Split(allowedOrigins, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowed[origin] = true
		}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next() // not a cross-origin browser request
			return
		}

		// The response depends on Origin, so caches (Cloudflare, the browser) must key on it
		c.Header("Vary", "Origin")
		if !allowed[origin] && (production || !localhostOrigin.MatchString(origin)) {
			c.Next() // no CORS headers: the browser blocks the response, curl still works
			return
		}

		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Expose-Headers", "ETag")

		// Preflight: If-None-Match isn't a "simple" header, so the browser asks first
		if c.Request.Method == http.MethodOptions && c.GetHeader("Access-Control-Request-Method") != "" {
			c.Header("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "If-None-Match")
			c.Header("Access-Control-Max-Age", "600")
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RequireAPIKeyForWrites lets reads through and makes every other method send the
// API key in the X-API-Key header.
// Think of this like Express middleware: app.use((req, res, next) => { ... next() })
//
// An empty apiKey fails closed: writes are refused, never left open.
func RequireAPIKeyForWrites(apiKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next() // like next() in Express
			return
		}

		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, ErrorResponse{Error: "writes are disabled: API_KEY is not configured"})
			return
		}

		// ConstantTimeCompare, so response timing doesn't reveal how much of the key matched
		provided := c.GetHeader("X-API-Key")
		if subtle.ConstantTimeCompare([]byte(provided), []byte(apiKey)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "missing or invalid X-API-Key"})
			return
		}
		c.Next()
	}
}
