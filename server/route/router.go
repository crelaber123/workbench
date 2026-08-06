package route

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"workbench/server/api"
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

	apiGroup := r.Group("/api")
	{
		apiGroup.GET("/version", func(c *gin.Context) {
			response.OK(c, gin.H{"version": Version})
		})
		apiGroup.GET("/dashboard", api.Dashboard)

		apiGroup.GET("/memos", api.MemoList)
		apiGroup.POST("/memos", api.MemoCreate)
		apiGroup.GET("/memos/search", api.MemoSearch)
		apiGroup.GET("/memos/:id", api.MemoGet)
		apiGroup.PATCH("/memos/:id", api.MemoUpdate)
		apiGroup.DELETE("/memos/:id", api.MemoDelete)
	}

	return r
}
