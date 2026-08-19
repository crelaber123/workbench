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

func LedgerCategoryList(c *gin.Context) {
	var req request.LedgerCategoryListReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.ListLedgerCategories(middleware.CurrentUserID(c), req.Kind)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"list": data})
}

func LedgerCategoryCreate(c *gin.Context) {
	var req request.LedgerCategoryCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CreateLedgerCategory(middleware.CurrentUserID(c), req.Kind, req.Name, req.Sort)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func LedgerCategoryUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.LedgerCategoryUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateLedgerCategory(middleware.CurrentUserID(c), id, req.Kind, req.Name, req.Sort)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func LedgerCategoryDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteLedgerCategory(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func LedgerEntryList(c *gin.Context) {
	var req request.LedgerEntryListReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.ListLedgerEntries(middleware.CurrentUserID(c), req.Cursor, req.Kind, req.CategoryID, req.Month)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func LedgerEntryCreate(c *gin.Context) {
	var req request.LedgerEntryCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CreateLedgerEntry(
		middleware.CurrentUserID(c), req.Kind, req.Amount, req.CategoryID, req.OccurredOn, req.Note,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func LedgerEntryUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.LedgerEntryUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateLedgerEntry(
		middleware.CurrentUserID(c), id, req.Kind, req.Amount, req.CategoryID, req.OccurredOn, req.Note,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func LedgerEntryDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteLedgerEntry(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func LedgerSummary(c *gin.Context) {
	var req request.LedgerSummaryReq
	if !bind.Query(c, &req) {
		return
	}
	data, code, err := service.LedgerSummary(middleware.CurrentUserID(c), req.Month)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}
