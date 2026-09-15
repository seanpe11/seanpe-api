package api

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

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
