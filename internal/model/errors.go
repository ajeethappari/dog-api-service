package model

import "errors"

var ErrDogNotFound = errors.New("dog not found")
var ErrDogNameTaken = errors.New("dog name already exists")

var (
	ErrInvalidDogPage    = errors.New("Page must be a positive integer")
	ErrInvalidDogLimit   = errors.New("Limit must be between 1 and 100")
	ErrDogNameRequired   = errors.New("Name is required")
	ErrEmptySubBreedName = errors.New("Sub-breed names must be non-empty")
)
