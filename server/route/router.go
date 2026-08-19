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
		apiGroup.POST("/auth/login", api.AuthLogin)
		// <img src> cannot send Authorization; proxy stays public with URL validation in handler.
		apiGroup.GET("/media/proxy", api.MediaProxy)

		auth := apiGroup.Group("")
		auth.Use(middleware.RequireAuth())
		{
			auth.GET("/auth/me", api.AuthMe)
			auth.POST("/auth/password", api.AuthChangePassword)

			auth.GET("/dashboard", api.Dashboard)

			auth.GET("/habits", api.HabitList)
			auth.POST("/habits", api.HabitCreate)
			auth.GET("/habits/calendar", api.HabitCalendar)
			auth.PATCH("/habits/:id", api.HabitUpdate)
			auth.DELETE("/habits/:id", api.HabitDelete)
			auth.POST("/habits/:id/check", api.HabitCheck)
			auth.POST("/habits/:id/uncheck", api.HabitUncheck)
			auth.GET("/habits/:id/stats", api.HabitStats)

			auth.GET("/ledger/categories", api.LedgerCategoryList)
			auth.POST("/ledger/categories", api.LedgerCategoryCreate)
			auth.PATCH("/ledger/categories/:id", api.LedgerCategoryUpdate)
			auth.DELETE("/ledger/categories/:id", api.LedgerCategoryDelete)
			auth.GET("/ledger/entries", api.LedgerEntryList)
			auth.POST("/ledger/entries", api.LedgerEntryCreate)
			auth.PATCH("/ledger/entries/:id", api.LedgerEntryUpdate)
			auth.DELETE("/ledger/entries/:id", api.LedgerEntryDelete)
			auth.GET("/ledger/summary", api.LedgerSummary)

			auth.GET("/anniversaries", api.AnniversaryList)
			auth.POST("/anniversaries", api.AnniversaryCreate)
			auth.PATCH("/anniversaries/:id", api.AnniversaryUpdate)
			auth.DELETE("/anniversaries/:id", api.AnniversaryDelete)

			auth.GET("/memos", api.MemoList)
			auth.POST("/memos", api.MemoCreate)
			auth.GET("/memos/search", api.MemoSearch)
			auth.GET("/memos/:id", api.MemoGet)
			auth.PATCH("/memos/:id", api.MemoUpdate)
			auth.DELETE("/memos/:id", api.MemoDelete)

			auth.GET("/memo-folders", api.MemoFolderList)
			auth.POST("/memo-folders", api.MemoFolderCreate)
			auth.PATCH("/memo-folders/:id", api.MemoFolderUpdate)
			auth.DELETE("/memo-folders/:id", api.MemoFolderDelete)

			auth.GET("/favorites", api.FavoriteList)
			auth.POST("/favorites", api.FavoriteCreate)
			auth.POST("/favorites/capture", api.FavoriteCapture)
			auth.POST("/favorites/:id/refresh", api.FavoriteRefresh)
			auth.GET("/favorites/:id/preview", api.FavoritePreview)
			auth.GET("/favorites/:id", api.FavoriteGet)
			auth.PATCH("/favorites/:id", api.FavoriteUpdate)
			auth.DELETE("/favorites/:id", api.FavoriteDelete)

			auth.GET("/fav-categories", api.FavCategoryList)
			auth.POST("/fav-categories", api.FavCategoryCreate)
			auth.PATCH("/fav-categories/:id", api.FavCategoryUpdate)
			auth.DELETE("/fav-categories/:id", api.FavCategoryDelete)

			auth.GET("/fav-tags", api.FavTagList)
			auth.POST("/fav-tags", api.FavTagCreate)
			auth.PATCH("/fav-tags/:id", api.FavTagUpdate)
			auth.DELETE("/fav-tags/:id", api.FavTagDelete)

			auth.POST("/tools/json", api.ToolJSON)
			auth.POST("/tools/timestamp", api.ToolTimestamp)
			auth.POST("/tools/base64", api.ToolBase64)
			auth.POST("/tools/uuid", api.ToolUUID)
			auth.POST("/tools/textstat", api.ToolTextStat)
			auth.POST("/tools/textcase", api.ToolTextCase)
			auth.POST("/tools/urlcodec", api.ToolURLCodec)
			auth.POST("/tools/markdown", api.ToolMarkdown)
			auth.POST("/tools/pomodoro", api.ToolPomodoro)
			auth.POST("/tools/lottery", api.ToolLottery)
			auth.POST("/tools/unitconv", api.ToolUnitConv)
			auth.POST("/tools/color", api.ToolColor)
			auth.POST("/tools/qrcode", api.ToolQRCode)
			auth.POST("/tools/hash", api.ToolHash)
			auth.POST("/tools/password", api.ToolPassword)
			auth.POST("/tools/regex", api.ToolRegex)
			auth.POST("/tools/dice", api.ToolDice)
			auth.POST("/tools/coin", api.ToolCoin)
			auth.POST("/tools/pickname", api.ToolPickName)
			auth.POST("/tools/rps", api.ToolRPS)
			auth.POST("/tools/numberguess", api.ToolNumberGuess)
			auth.POST("/tools/memory", api.ToolMemory)
			auth.POST("/tools/fortune", api.ToolFortune)
			auth.POST("/tools/idiomchain", api.ToolIdiomChain)
			auth.POST("/tools/bmi", api.ToolBMI)
			auth.POST("/tools/mortgage", api.ToolMortgage)
			auth.POST("/tools/countdown", api.ToolCountdown)
			auth.POST("/tools/agezodiac", api.ToolAgeZodiac)
			auth.POST("/tools/worldclock", api.ToolWorldClock)
			auth.POST("/tools/tipsplit", api.ToolTipSplit)
			auth.POST("/tools/water", api.ToolWater)
			auth.POST("/tools/kinship", api.ToolKinship)

			auth.POST("/settings/test-db", api.SettingsTestDB)

			admin := auth.Group("")
			admin.Use(middleware.RequireAdmin())
			{
				admin.GET("/users", api.UserList)
				admin.POST("/users", api.UserCreate)
				admin.PATCH("/users/:id/status", api.UserSetStatus)
				admin.POST("/users/:id/password", api.UserResetPassword)
			}
		}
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
