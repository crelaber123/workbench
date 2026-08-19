package bind

import (
	"github.com/gin-gonic/gin"

	"workbench/server/api/request"
	"workbench/server/util/errors"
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

// URIID binds path :id and ensures it is a positive integer.
func URIID(c *gin.Context) (id int64, ok bool) {
	var uri request.IDUriReq
	if err := c.ShouldBindUri(&uri); err != nil {
		response.LogError(c, err, "bind param failed")
		response.Error(c, errors.CodeBadRequest, "ID 须为正整数")
		return 0, false
	}
	if !uri.Valid() {
		response.Error(c, errors.CodeBadRequest, "ID 须为正整数")
		return 0, false
	}
	return uri.ID, true
}
