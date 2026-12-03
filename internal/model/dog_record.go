package model

import "time"

type DogRecord struct {
	ID        string   `json:"id"`
	Name      string   `json:"name" validate:"required"`
	SubBreeds []string `json:"subBreeds" validate:"dive,required"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type DogPagination struct {
	Page  *string
	Limit *string
}
