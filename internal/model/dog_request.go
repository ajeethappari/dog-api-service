package model

type CreateDogRequest struct {
	Name      string   `json:"name" binding:"required"`
	SubBreeds []string `json:"subBreeds" binding:"dive,required"`
}
