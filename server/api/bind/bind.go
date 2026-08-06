package bind

import (
	"github.com/gin-gonic/gin"

	"workbench/server/util/response"
)

func JSON(c *gin.Context, obj any) bool {
	if err := c.ShouldBindJSON(obj); err != nil {
		response.BindParamError(c, err)
		return false
	}
	return true
}

func Query(c *gin.Context, obj any) bool {
	if err := c.ShouldBindQuery(obj); err != nil {
		response.BindParamError(c, err)
		return false
	}
	return true
}

func URI(c *gin.Context, obj any) bool {
	if err := c.ShouldBindUri(obj); err != nil {
		response.BindParamError(c, err)
		return false
	}
	return true
}
