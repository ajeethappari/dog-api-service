package service

import "dog-api-service/internal/repository"

type service struct{
	repo repository.DogRepository
}

func New(repo repository.DogRepository) *service{
	return &service{repo: repo}
}