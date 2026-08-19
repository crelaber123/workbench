package api

import (
	"github.com/gin-gonic/gin"

	"workbench/server/middleware"
	"workbench/server/service"
	"workbench/server/util/errors"
	"workbench/server/util/response"
)

func Dashboard(c *gin.Context) {
	data, code, err := service.GetDashboard(middleware.CurrentUserID(c))
	if err != nil {
		response.HandlerChainError(c, err, code, errors.Message(code))
		return
	}
	response.OK(c, data)
}
