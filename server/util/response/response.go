package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"workbench/server/util/bindmsg"
	"workbench/server/util/errors"
	"workbench/server/util/logger"
)

type body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, body{Code: errors.CodeOK, Message: "ok", Data: data})
}

func Error(c *gin.Context, code int, msg string) {
	if msg == "" {
		msg = errors.Message(code)
	}
	httpStatus := http.StatusOK
	switch code {
	case errors.CodeUnauthorized:
		httpStatus = http.StatusUnauthorized
	case errors.CodeForbidden:
		httpStatus = http.StatusForbidden
	}
	c.JSON(httpStatus, body{Code: code, Message: msg})
}

func LogError(c *gin.Context, err error, msg string) {
	traceID, _ := c.Get("traceId")
	tid, _ := traceID.(string)
	logger.APIError(tid, err, msg)
}

func HandlerChainError(c *gin.Context, err error, code int, msg string) {
	LogError(c, err, msg)
	if msg == "" {
		msg = errors.Message(code)
	}
	Error(c, code, msg)
}

func BindParamError(c *gin.Context, err error) {
	LogError(c, err, "bind param failed")
	Error(c, errors.CodeBadRequest, bindmsg.Format(err))
}
