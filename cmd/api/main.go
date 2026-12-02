package main

import (
	"context"
	"log/slog"
	"net"

	"dog-api-service/internal/config"
	"dog-api-service/internal/controller"
	"dog-api-service/internal/logger"
	"dog-api-service/internal/repository"
	"dog-api-service/internal/service"

	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func main() {

	//config
	env := viper.New()
	env.AutomaticEnv()
	cfg, err := config.New(env)
	if err != nil {
		slog.Error("configuration error", "error", err)
		return
	}

	//logging
	log := logger.New(cfg.LogLevel, cfg.AppEnv)
	slog.SetDefault(log)

	// MongoDB
	mongoOptions := options.Client().ApplyURI(cfg.MongoDBURI).SetTimeout(cfg.MongoDBTimeout)
	mongoClient, err := mongo.Connect(mongoOptions)
	if err != nil {
		log.Error("could not initialize MongoDB client", "error", err)
		return
	}
	disconnectMongo := func() {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.MongoDBTimeout)
		defer cancel()
		if err := mongoClient.Disconnect(ctx); err != nil {
			log.Error("MongoDB disconnect failed", "error", err)
		}
	}
	defer disconnectMongo()

	// OpenTelemetry request tracing
	tracerProvider := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.NeverSample()))
	shutdownTracing := func() {
		if err := tracerProvider.Shutdown(context.Background()); err != nil {
			log.Error("OpenTelemetry shutdown failed", "error", err)
		}
	}
	defer shutdownTracing()

	//insalizing repo, service and controller
	repo := repository.New(mongoClient.Database(cfg.MongoDBDatabase))
	svc := service.New(repo)
	ctrl := controller.NewDogController(svc)

	router := controller.NewRouter(tracerProvider, cfg.CORSOrigins)
	controller.RegisterHandlers(router, ctrl)
	if err := router.Run(net.JoinHostPort("", cfg.HTTPPort)); err != nil {
		log.Error("could not run HTTP server", "error", err)
	}
}
