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

func AuthLogin(c *gin.Context) {
	var req request.AuthLoginReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.Login(req.Username, req.Password)
	if err != nil {
		response.HandlerChainError(c, err, code, err.Error())
		return
	}
	response.OK(c, data)
}

func AuthMe(c *gin.Context) {
	data, code, err := service.GetMe(middleware.CurrentUserID(c))
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}

func AuthChangePassword(c *gin.Context) {
	var req request.ChangePasswordReq
	if !bind.JSON(c, &req) {
		return
	}
	code, err := service.ChangeMyPassword(middleware.CurrentUserID(c), req.OldPassword, req.NewPassword)
	if err != nil {
		response.HandlerChainError(c, err, code, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func UserList(c *gin.Context) {
	data, code, err := service.ListUsers()
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, gin.H{"list": data})
}

func UserCreate(c *gin.Context) {
	var req request.UserCreateReq
	if !bind.JSON(c, &req) {
		return
	}
	data, code, err := service.CreateUser(req.Username, req.Password, req.Role)
	if err != nil {
		response.HandlerChainError(c, err, code, err.Error())
		return
	}
	response.OK(c, data)
}

func UserSetStatus(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.UserStatusReq
	if !bind.JSON(c, &req) {
		return
	}
	code, err := service.SetUserStatus(middleware.CurrentUserID(c), id, req.Status)
	if err != nil {
		response.HandlerChainError(c, err, code, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func UserResetPassword(c *gin.Context) {
	id, ok := bind.URIID(c)
	if !ok {
		return
	}
	var req request.UserPasswordReq
	if !bind.JSON(c, &req) {
		return
	}
	code, err := service.ResetUserPassword(id, req.Password)
	if err != nil {
		response.HandlerChainError(c, err, code, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}
