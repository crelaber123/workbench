package api

import (
	"github.com/gin-gonic/gin"

	"workbench/server/api/bind"
	"workbench/server/api/request"
	"workbench/server/service"
	"workbench/server/util/errors"
	"workbench/server/util/response"
)

func MemoList(c *gin.Context) {
	var req request.MemoListReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.ListMemos(req.Cursor)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoSearch(c *gin.Context) {
	var req request.MemoSearchReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.SearchMemos(req.Q, req.Cursor)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoGet(c *gin.Context) {
	var uri request.IDUriReq
	if !bind.URI(c, &uri) || !uri.Valid() {
		if c.Writer.Written() {
			return
		}
		response.Error(c, errors.CodeBadRequest, errors.Message(errors.CodeBadRequest))
		return
	}
	data, code, err := service.GetMemo(uri.ID)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoCreate(c *gin.Context) {
	var req request.MemoCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CreateMemo(req.Title, req.Body, req.IsTodo, req.IsDone, req.IsPinned, req.TagNames)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoUpdate(c *gin.Context) {
	var uri request.IDUriReq
	if !bind.URI(c, &uri) || !uri.Valid() {
		if !c.Writer.Written() {
			response.Error(c, errors.CodeBadRequest, errors.Message(errors.CodeBadRequest))
		}
		return
	}
	var req request.MemoUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	tagsSet := req.TagNames != nil
	data, code, err := service.UpdateMemo(uri.ID, req.Title, req.Body, req.IsTodo, req.IsDone, req.IsPinned, req.TagNames, tagsSet)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoDelete(c *gin.Context) {
	var uri request.IDUriReq
	if !bind.URI(c, &uri) || !uri.Valid() {
		if !c.Writer.Written() {
			response.Error(c, errors.CodeBadRequest, errors.Message(errors.CodeBadRequest))
		}
		return
	}
	code, err := service.DeleteMemo(uri.ID)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}
