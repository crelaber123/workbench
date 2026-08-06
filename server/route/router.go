package route

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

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

		apiGroup.GET("/favorites", api.FavoriteList)
		apiGroup.POST("/favorites", api.FavoriteCreate)
		apiGroup.POST("/favorites/capture", api.FavoriteCapture)
		apiGroup.GET("/favorites/:id", api.FavoriteGet)
		apiGroup.PATCH("/favorites/:id", api.FavoriteUpdate)
		apiGroup.DELETE("/favorites/:id", api.FavoriteDelete)

		apiGroup.POST("/tools/json", api.ToolJSON)
		apiGroup.POST("/tools/timestamp", api.ToolTimestamp)
		apiGroup.POST("/tools/base64", api.ToolBase64)
		apiGroup.POST("/tools/uuid", api.ToolUUID)

		apiGroup.POST("/settings/test-db", api.SettingsTestDB)
	}

	mountStatic(r)
	return r
}

func mountStatic(r *gin.Engine) {
	staticDir := "static"
	if st, err := os.Stat(staticDir); err != nil || !st.IsDir() {
		return
	}
	r.Static("/assets", filepath.Join(staticDir, "assets"))
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "not found"})
			return
		}
		index := filepath.Join(staticDir, "index.html")
		if _, err := os.Stat(index); err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		// try file under static first
		rel := strings.TrimPrefix(c.Request.URL.Path, "/")
		candidate := filepath.Join(staticDir, rel)
		if rel != "" {
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				c.File(candidate)
				return
			}
		}
		c.File(index)
	})
}
