package controller

import (
	"net/http"

	"dog-api-service/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// NewRouter creates the router and applies the HTTP middleware.
func NewRouter(
	tracerProvider trace.TracerProvider,
	corsOrigins []string,
) *gin.Engine {
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.HandleMethodNotAllowed = true
	router.Use(
		otelgin.Middleware("dog-api-service",
			otelgin.WithTracerProvider(tracerProvider),
			otelgin.WithPropagators(propagation.TraceContext{}),
		),
		middleware.RequestID,
		func(ginCtx *gin.Context) {
			ginCtx.Header("X-Content-Type-Options", "nosniff")
		},
		middleware.Recovery(),
		middleware.CORS(corsOrigins),
	)

	return router
}

// RegisterHandlers registers the dog and health routes.
func RegisterHandlers(router *gin.Engine, dogController DogController) {
	dogs := router.Group("/api/v1/dogs")
	dogs.GET("", dogController.GetDogs)
	dogs.POST("", dogController.CreateDog)
	dogs.PUT("", dogController.UpdateByName)
	dogs.DELETE("", dogController.DeleteByName)

	router.GET("/health", func(ginCtx *gin.Context) {
		ginCtx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

}
