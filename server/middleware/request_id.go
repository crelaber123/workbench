package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const HeaderRequestID = "X-Request-ID"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		tid := c.GetHeader(HeaderRequestID)
		if tid == "" {
			tid = uuid.NewString()
		}
		c.Set("traceId", tid)
		c.Writer.Header().Set(HeaderRequestID, tid)
		c.Next()
	}
}
