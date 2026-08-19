package api

import (
	"github.com/gin-gonic/gin"

	"workbench/server/api/bind"
	"workbench/server/api/request"
	"workbench/server/middleware"
	"workbench/server/service"
	"workbench/server/util/errors"
	"workbench/server/util/response"
)

func MemoList(c *gin.Context) {
	var req request.MemoListReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.ListMemos(middleware.CurrentUserID(c), req.Cursor, req.FolderID)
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
	data, code, err := service.SearchMemos(middleware.CurrentUserID(c), req.Q, req.Cursor)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoGet(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	data, code, err := service.GetMemo(middleware.CurrentUserID(c), id)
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
	folderID := int64(0)
	if req.FolderID != nil {
		folderID = *req.FolderID
	}
	data, code, err := service.CreateMemo(
		middleware.CurrentUserID(c),
		req.Title, req.Body, req.IsTodo, req.IsDone, req.IsPinned, folderID, req.TagNames,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.MemoUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	tagsSet := req.TagNames != nil
	data, code, err := service.UpdateMemo(
		middleware.CurrentUserID(c), id, req.Title, req.Body, req.IsTodo, req.IsDone, req.IsPinned, req.FolderID, req.TagNames, tagsSet,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteMemo(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func MemoFolderList(c *gin.Context) {
	data, code, err := service.ListMemoFolders(middleware.CurrentUserID(c))
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"list": data})
}

func MemoFolderCreate(c *gin.Context) {
	var req request.MemoFolderCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CreateMemoFolder(middleware.CurrentUserID(c), req.Name, req.ParentID, req.Sort)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoFolderUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.MemoFolderUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateMemoFolder(middleware.CurrentUserID(c), id, req.Name, req.ParentID, req.Sort)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func MemoFolderDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteMemoFolder(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}
