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

func AnniversaryList(c *gin.Context) {
	var req request.AnniversaryListReq
	if !bind.Query(c, &req) {
		return
	}
	uid := middleware.CurrentUserID(c)
	if req.Soon == 1 {
		data, code, err := service.ListAnniversariesSoon(uid, req.Within)
		if err != nil {
			response.HandlerChainError(c, err, code, errors.Message(code))
			return
		}
		response.OK(c, gin.H{"list": data})
		return
	}
	data, code, err := service.ListAnniversaries(uid)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"list": data})
}

func AnniversaryCreate(c *gin.Context) {
	var req request.AnniversaryCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	remind := 7
	if req.RemindDays != nil {
		remind = *req.RemindDays
	}
	data, code, err := service.CreateAnniversary(
		middleware.CurrentUserID(c), req.Title, req.EventOn, req.Cycle, remind, req.Note,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func AnniversaryUpdate(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.AnniversaryUpdateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.UpdateAnniversary(
		middleware.CurrentUserID(c), id, req.Title, req.EventOn, req.Cycle, req.RemindDays, req.Note,
	)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func AnniversaryDelete(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	code, err := service.DeleteAnniversary(middleware.CurrentUserID(c), id)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"ok": true})
}
