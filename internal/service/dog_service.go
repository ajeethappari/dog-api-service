package service

import (
	"context"
	"strconv"
	"strings"

	"dog-api-service/internal/logger"
	"dog-api-service/internal/model"
	"dog-api-service/internal/validator"
)

type DogService interface {
	List(ctx context.Context, name string) ([]model.DogRecord, error)
	ListPage(ctx context.Context, name, search string, pagination model.DogPagination) ([]model.DogRecord, int64, error)
	Create(ctx context.Context, dog model.DogRecord) (model.DogRecord, error)
	UpdateByName(ctx context.Context, name string, dog model.DogRecord) (model.DogRecord, error)
	DeleteByName(ctx context.Context, name string) error
}

func (s *service) List(ctx context.Context, name string) ([]model.DogRecord, error) {
	log := logger.GetLogger(ctx, logger.LayerService, "List")
	log.DebugContext(ctx, "listing dogs")

	dogs, err := s.repo.List(ctx, name)
	if err != nil {
		log.Error("failed to list dogs", "error", err)
		return nil, err
	}
	log.Info("dogs listed successfully", "count", len(dogs))
	return dogs, nil
}

func (s *service) ListPage(ctx context.Context, name, search string, pagination model.DogPagination) ([]model.DogRecord, int64, error) {
	log := logger.GetLogger(ctx, logger.LayerService, "ListPage")
	page := model.DogPageParams{
		Page:  parsePageValue(pagination.Page, 1),
		Limit: parsePageValue(pagination.Limit, 10),
	}
	if err := validator.ValidateDogPageParams(page); err != nil {
		log.Error("invalid dog pagination", "error", err)
		return nil, 0, err
	}

	offset := (page.Page - 1) * page.Limit
	dogs, total, err := s.repo.ListPage(ctx, name, search, offset, page.Limit)
	if err != nil {
		log.Error("failed to list dog page", "error", err)
		return nil, 0, err
	}
	log.Info("dog page retrieved successfully", "count", len(dogs), "total", total)
	return dogs, total, nil
}

func parsePageValue(raw *string, defaultValue int64) int64 {
	if raw == nil {
		return defaultValue
	}
	value, err := strconv.ParseInt(*raw, 10, 32)
	if err != nil {
		return 0
	}
	return value
}

func (s *service) Create(ctx context.Context, dog model.DogRecord) (model.DogRecord, error) {
	log := logger.GetLogger(ctx, logger.LayerService, "Create")
	dog, err := normalizeDogRecord(dog)
	if err != nil {
		log.Error("invalid dog record", "error", err)
		return model.DogRecord{}, err
	}
	created, err := s.repo.Create(ctx, dog)
	if err != nil {
		log.Error("failed to create dog", "error", err)
		return model.DogRecord{}, err
	}
	log.Info("dog created successfully", "dog_id", created.ID)
	return created, nil
}

func (s *service) UpdateByName(ctx context.Context, name string, dog model.DogRecord) (model.DogRecord, error) {
	log := logger.GetLogger(ctx, logger.LayerService, "UpdateByName")
	dog, err := normalizeDogRecord(dog)
	if err != nil {
		log.Error("invalid dog record", "error", err)
		return model.DogRecord{}, err
	}
	updated, err := s.repo.UpdateByName(ctx, name, dog)
	if err != nil {
		log.Error("failed to update dog", "error", err)
		return model.DogRecord{}, err
	}
	log.Info("dog updated successfully", "dog_id", updated.ID)
	return updated, nil
}

func (s *service) DeleteByName(ctx context.Context, name string) error {
	log := logger.GetLogger(ctx, logger.LayerService, "DeleteByName")
	if err := s.repo.DeleteByName(ctx, name); err != nil {
		log.Error("failed to delete dog", "error", err)
		return err
	}
	log.Info("dog deleted successfully")
	return nil
}

func normalizeDogRecord(dog model.DogRecord) (model.DogRecord, error) {
	dog.Name = strings.TrimSpace(dog.Name)
	subBreeds := make([]string, len(dog.SubBreeds))
	for i, name := range dog.SubBreeds {
		subBreeds[i] = strings.TrimSpace(name)
	}
	dog.SubBreeds = subBreeds

	if err := validator.ValidateDogRecord(dog); err != nil {
		return model.DogRecord{}, err
	}
	return dog, nil
}
