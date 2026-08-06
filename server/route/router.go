package route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"workbench/server/middleware"
	"workbench/server/util/response"
)

const Version = "0.1.0"

func InitRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestID())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		api.GET("/version", func(c *gin.Context) {
			response.OK(c, gin.H{"version": Version})
		})
	}

	return r
}
