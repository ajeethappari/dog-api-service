package controller

import "dog-api-service/internal/service"

type Controller struct{
	service service.DogService
}

func NewDogController(service service.DogService) *Controller{
	return &Controller{service: service}

}