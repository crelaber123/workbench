package api

import (
	"github.com/gin-gonic/gin"

	"workbench/server/api/bind"
	"workbench/server/api/request"
	"workbench/server/service"
	"workbench/server/util/errors"
	"workbench/server/util/response"
)

func ToolJSON(c *gin.Context) {
	var req request.ToolJSONReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessJSON(req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolTimestamp(c *gin.Context) {
	var req request.ToolTimestampReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessTimestamp(req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolBase64(c *gin.Context) {
	var req request.ToolBase64Req
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.ProcessBase64(req.Raw, req.Mode)
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func ToolUUID(c *gin.Context) {
	data, code, err := service.ProcessUUID()
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func SettingsTestDB(c *gin.Context) {
	data, code, err := service.TestDB()
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}
