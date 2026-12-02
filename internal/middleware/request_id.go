package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type contextKey string

const requestIDKey contextKey = "request_id"

func RequestID(ginCtx *gin.Context) {
	id, err := uuid.Parse(strings.TrimSpace(ginCtx.GetHeader("X-Request-ID")))
	if err != nil {
		id, err = uuid.NewRandom()
		if err != nil {
			ginCtx.AbortWithStatus(http.StatusInternalServerError)
			return
		}
	}
	idString := id.String()
	ctx := context.WithValue(ginCtx.Request.Context(), requestIDKey, idString)
	ginCtx.Request = ginCtx.Request.WithContext(ctx)
	ginCtx.Header("X-Request-ID", idString)
	ginCtx.Next()
}

func GetRequestID(ctx context.Context) string { v, _ := ctx.Value(requestIDKey).(string); return v }
