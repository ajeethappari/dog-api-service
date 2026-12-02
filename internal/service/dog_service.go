package service

import (
	"context"

	"dog-api-service/internal/logger"
)

type DogService interface {
	List(ctx context.Context)
}

func (s *service) List(ctx context.Context) {
	logger.GetLogger(ctx, "service", "List").DebugContext(ctx, "listing dogs")
	s.repo.List(ctx)
}
