package middleware

import (
	"dog-api-service/internal/logger"
	"github.com/gin-gonic/gin"
	"net/http"
	"runtime/debug"
)

func Recovery() gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		defer func() {
			if v := recover(); v != nil {
				ctx := ginCtx.Request.Context()
				logger.GetLogger(ctx, logger.LayerMiddleware, "Recovery").ErrorContext(ctx, "panic recovered", "request_id", GetRequestID(ctx), "panic", v, "stack", string(debug.Stack()))
				if ginCtx.Writer.Written() {
					ginCtx.Abort()
					return
				}
				ginCtx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": gin.H{"code": "INTERNAL_ERROR", "message": "An unexpected error occurred"},
				})
			}
		}()
		ginCtx.Next()
	}
}
