package model

type DogRecord struct {
	ID        string   `json:"id"`
	Name      string   `json:"name" validate:"required"`
	SubBreeds []string `json:"subBreeds" validate:"dive,required"`
}

type DogPagination struct {
	Page  *string
	Limit *string
}
