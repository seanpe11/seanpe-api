package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func BlogRouter(router *gin.RouterGroup) {
	router.GET("/posts")
}
