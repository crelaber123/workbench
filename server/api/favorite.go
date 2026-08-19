package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"workbench/server/api/bind"
	"workbench/server/api/request"
	"workbench/server/middleware"
	"workbench/server/service"
	"workbench/server/util/capture"
	"workbench/server/util/errors"
	"workbench/server/util/response"
)

func FavoriteList(c *gin.Context) {
	var req request.FavoriteListReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.ListFavorites(middleware.CurrentUserID(c), req.Cursor, req.Source, req.CategoryID, req.TagID, req.Q)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteCapture(c *gin.Context) {
	var req request.FavoriteCaptureReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CaptureFavorite(middleware.CurrentUserID(c), req.Raw)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteCreate(c *gin.Context) {
	var req request.FavoriteCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CreateFavoriteManual(
		middleware.CurrentUserID(c),
		req.Source, req.URL, req.Title, req.Summary, req.Note, req.IsStarred, req.CategoryID, req.TagIDs,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteGet(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	data, code, err := service.GetFavorite(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.FavoriteUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateFavorite(
		middleware.CurrentUserID(c),
		id, req.Title, req.Summary, req.Note, req.URL, req.Source, req.IsStarred,
		req.CategoryID, req.TagIDs, req.SetTags,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteRefresh(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	data, code, err := service.RefreshFavorite(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteFavorite(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func FavoritePreview(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	data, code, err := service.PreviewFavorite(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MediaProxy(c *gin.Context) {
	var req request.MediaProxyReq
	if !bind.Query(c, &req) {
		return
	}
	raw := strings.TrimSpace(req.U)
	if raw == "" {
		response.Error(c, errors.CodeBadRequest, "媒体地址不能为空")
		return
	}
	ct, body, err := capture.ProxyMedia(raw, 15)
	if err != nil {
		response.HandlerChainError(c, fmt.Errorf("media proxy u=%q: %w", raw, err), errors.CodeInternal, "媒体加载失败")
		return
	}
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, ct, body)
}

func FavCategoryList(c *gin.Context) {
	data, code, err := service.ListFavCategories(middleware.CurrentUserID(c))
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"list": data})
}

func FavCategoryCreate(c *gin.Context) {
	var req request.FavCategoryCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CreateFavCategory(middleware.CurrentUserID(c), req.Name, req.Sort)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavCategoryUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.FavCategoryUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateFavCategory(middleware.CurrentUserID(c), id, req.Name, req.Sort)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavCategoryDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteFavCategory(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func FavTagList(c *gin.Context) {
	data, code, err := service.ListFavTags(middleware.CurrentUserID(c))
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"list": data})
}

func FavTagCreate(c *gin.Context) {
	var req request.FavTagCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CreateFavTag(middleware.CurrentUserID(c), req.Name)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavTagUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.FavTagUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateFavTag(middleware.CurrentUserID(c), id, req.Name)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavTagDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteFavTag(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}
