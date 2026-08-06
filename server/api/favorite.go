package api

import (
	"github.com/gin-gonic/gin"

	"workbench/server/api/bind"
	"workbench/server/api/request"
	"workbench/server/service"
	"workbench/server/util/errors"
	"workbench/server/util/response"
)

func FavoriteList(c *gin.Context) {
	var req request.FavoriteListReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.ListFavorites(req.Cursor, req.Source, req.Q)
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
	data, code, err := service.CaptureFavorite(req.Raw)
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
	data, code, err := service.CreateFavoriteManual(req.Source, req.URL, req.Title, req.Note, req.IsStarred)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteGet(c *gin.Context) {
	var uri request.IDUriReq
	if !bind.URI(c, &uri) || !uri.Valid() {
		if !c.Writer.Written() {
			response.Error(c, errors.CodeBadRequest, errors.Message(errors.CodeBadRequest))
		}
		return
	}
	data, code, err := service.GetFavorite(uri.ID)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteUpdate(c *gin.Context) {
	var uri request.IDUriReq
	if !bind.URI(c, &uri) || !uri.Valid() {
		if !c.Writer.Written() {
			response.Error(c, errors.CodeBadRequest, errors.Message(errors.CodeBadRequest))
		}
		return
	}
	var req request.FavoriteUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateFavorite(uri.ID, req.Title, req.Note, req.URL, req.Source, req.IsStarred)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func FavoriteDelete(c *gin.Context) {
	var uri request.IDUriReq
	if !bind.URI(c, &uri) || !uri.Valid() {
		if !c.Writer.Written() {
			response.Error(c, errors.CodeBadRequest, errors.Message(errors.CodeBadRequest))
		}
		return
	}
	code, err := service.DeleteFavorite(uri.ID)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}
