package validator

import (
	"errors"
	"strings"

	"dog-api-service/internal/model"

	playground "github.com/go-playground/validator/v10"
)

type fieldError struct {
	field string
}

var instance = playground.New(playground.WithRequiredStructEnabled())

func ValidateDogPageParams(params model.DogPageParams) error {
	fields, err := validateStruct(params)
	if err != nil {
		return err
	}
	if len(fields) == 0 {
		return nil
	}
	if fields[0].field == "Page" {
		return model.ErrInvalidDogPage
	}
	return model.ErrInvalidDogLimit
}

func ValidateDogRecord(dog model.DogRecord) error {
	fields, err := validateStruct(dog)
	if err != nil {
		return err
	}
	if len(fields) == 0 {
		return nil
	}
	if fields[0].field == "Name" {
		return model.ErrDogNameRequired
	}
	return model.ErrEmptySubBreedName
}

func DogRequestMessage(err error) (string, bool) {
	var validationErrors playground.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return "", false
	}
	for _, field := range validationErrors {
		switch {
		case field.StructField() == "Name":
			return model.ErrDogNameRequired.Error(), true
		case strings.HasPrefix(field.StructField(), "SubBreeds["):
			return model.ErrEmptySubBreedName.Error(), true
		}
	}
	return "Invalid dog input", true
}

func validateStruct(value any) ([]fieldError, error) {
	err := instance.Struct(value)
	if err == nil {
		return nil, nil
	}

	var validationErrors playground.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return nil, err
	}
	fields := make([]fieldError, len(validationErrors))
	for i, validationError := range validationErrors {
		fields[i] = fieldError{field: validationError.StructField()}
	}
	return fields, nil
}
