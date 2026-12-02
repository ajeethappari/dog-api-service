package middleware

import (
	"net/http"
	"strings"
	"github.com/gin-gonic/gin"
)

func CORS(origins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		if o = strings.TrimSpace(o); o != "" {
			allowed[o] = struct{}{}
		}
	}
	return func(ginCtx *gin.Context) {
		origin := ginCtx.GetHeader("Origin")
		_, ok := allowed[origin]
		if ok {
			ginCtx.Header("Access-Control-Allow-Origin", origin)
			ginCtx.Writer.Header().Add("Vary", "Origin")
			ginCtx.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			ginCtx.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
			ginCtx.Header("Access-Control-Expose-Headers", "X-Request-ID")
			ginCtx.Header("Access-Control-Max-Age", "600")
		}
		if ginCtx.Request.Method == http.MethodOptions {
			if origin != "" && !ok {
				ginCtx.Abort()
				ginCtx.String(http.StatusForbidden, "origin not allowed\n")
				return
			}
			ginCtx.AbortWithStatus(http.StatusNoContent)
			return
		}
		ginCtx.Next()
	}
}
