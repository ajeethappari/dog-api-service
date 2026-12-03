package model

type DogPageParams struct {
	Page  int64 `validate:"gte=1"`
	Limit int64 `validate:"gte=1,lte=100"`
}
