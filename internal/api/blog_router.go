package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func BlogRouter(router *gin.RouterGroup) {
	// Placeholder until the blog is built: say so, rather than answering an empty 200
	router.GET("/posts", func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, ErrorResponse{Error: "blog posts are not implemented yet"})
	})
}
