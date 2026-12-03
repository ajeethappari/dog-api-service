package controller

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"dog-api-service/internal/logger"
	"dog-api-service/internal/model"
	"dog-api-service/internal/validator"

	"github.com/gin-gonic/gin"
)

type DogController interface {
	GetDogs(ginCtx *gin.Context)
	CreateDog(ginCtx *gin.Context)
	UpdateByName(ginCtx *gin.Context)
	DeleteByName(ginCtx *gin.Context)
}

func (c *Controller) GetDogs(ginCtx *gin.Context) {

	log := logger.GetLogger(ginCtx, logger.LayerController, "GetDogs")

	query, err := url.ParseQuery(ginCtx.Request.URL.RawQuery)
	if err != nil {
		log.Error("invalid query parameters", "error", err)
		ginCtx.AbortWithStatusJSON(http.StatusBadRequest, model.NewErrorResponse("BAD_REQUEST", "Invalid query parameters"))
		return
	}

	//adding name to logs
	name := strings.TrimSpace(query.Get("name"))
	ctx := logger.WithName(ginCtx.Request.Context(), name)
	ginCtx.Request = ginCtx.Request.WithContext(ctx)
	log = logger.GetLogger(ctx, logger.LayerController, "GetDogs")

	if !query.Has("page") && !query.Has("limit") && !query.Has("q") {
		dogs, err := c.service.List(ctx, name)
		if err != nil {
			c.dogError(ginCtx, err)
			return
		}
		log.Info("dog list retrieved", "count", len(dogs))
		ginCtx.JSON(http.StatusOK, dogs)
		return
	}

	var pagination model.DogPagination
	if query.Has("page") {
		page := query.Get("page")
		pagination.Page = &page
	}
	if query.Has("limit") {
		limit := query.Get("limit")
		pagination.Limit = &limit
	}
	search := strings.TrimSpace(query.Get("q"))

	dogs, total, err := c.service.ListPage(ctx, name, search, pagination)
	if err != nil {
		c.dogError(ginCtx, err)
		return
	}

	log.Info("dog page retrieved", "count", len(dogs), "total", total)
	ginCtx.JSON(http.StatusOK, gin.H{"items": dogs, "total": total})
}

func (c *Controller) CreateDog(ginCtx *gin.Context) {
	input, ok := readDogInput(ginCtx)
	if !ok {
		return
	}
	ctx := logger.WithName(ginCtx.Request.Context(), input.Name)
	ginCtx.Request = ginCtx.Request.WithContext(ctx)
	dog, err := c.service.Create(ctx, input)
	if err != nil {
		c.dogError(ginCtx, err)
		return
	}
	logger.GetLogger(ctx, logger.LayerController, "CreateDog").Info("dog created successfully")
	ginCtx.JSON(http.StatusCreated, dog)
}

func (c *Controller) UpdateByName(ginCtx *gin.Context) {
	name, ok := requiredDogName(ginCtx)
	if !ok {
		return
	}
	input, ok := readDogInput(ginCtx)
	if !ok {
		return
	}
	dog, err := c.service.UpdateByName(ginCtx.Request.Context(), name, input)
	if err != nil {
		c.dogError(ginCtx, err)
		return
	}
	logger.GetLogger(ginCtx.Request.Context(), logger.LayerController, "UpdateByName").Info("dog updated successfully")
	ginCtx.JSON(http.StatusOK, dog)
}

func (c *Controller) DeleteByName(ginCtx *gin.Context) {
	name, ok := requiredDogName(ginCtx)
	if !ok {
		return
	}
	if err := c.service.DeleteByName(ginCtx.Request.Context(), name); err != nil {
		c.dogError(ginCtx, err)
		return
	}
	logger.GetLogger(ginCtx.Request.Context(), logger.LayerController, "DeleteByName").Info("dog deleted successfully")
	ginCtx.Status(http.StatusNoContent)
}

func requiredDogName(ginCtx *gin.Context) (string, bool) {
	log := logger.GetLogger(ginCtx, logger.LayerController, "requiredDogName")

	query, err := url.ParseQuery(ginCtx.Request.URL.RawQuery)
	if err != nil {
		log.Error("invalid query parameters", "error", err)
		ginCtx.AbortWithStatusJSON(http.StatusBadRequest, model.NewErrorResponse("BAD_REQUEST", "Invalid query parameters"))
		return "", false
	}

	names := query["name"]
	if len(names) == 1 {
		if name := strings.TrimSpace(names[0]); name != "" {
			ginCtx.Request = ginCtx.Request.WithContext(logger.WithName(ginCtx.Request.Context(), name))
			return name, true
		}
	}

	log.Error("dog name missing or invalid")
	ginCtx.AbortWithStatusJSON(http.StatusBadRequest, model.NewErrorResponse("BAD_REQUEST", "dog name missing"))
	return "", false
}

func readDogInput(ginCtx *gin.Context) (model.DogRecord, bool) {
	log := logger.GetLogger(ginCtx, logger.LayerController, "readDogInput")

	var input model.CreateDogRequest
	if err := ginCtx.ShouldBindJSON(&input); err != nil {
		message := "Expected one JSON object with name and subBreeds"

		if validationMessage, ok := validator.DogRequestMessage(err); ok {
			log.Error("dog request validation failed", "error", err)
			message = validationMessage
		} else {
			log.Error("invalid dog request JSON", "error", err)
		}

		ginCtx.AbortWithStatusJSON(http.StatusBadRequest, model.NewErrorResponse("BAD_REQUEST", message))
		return model.DogRecord{}, false
	}

	return model.DogRecord{Name: input.Name, SubBreeds: input.SubBreeds}, true
}

func (c *Controller) dogError(ginCtx *gin.Context, err error) {

	log := logger.GetLogger(ginCtx, logger.LayerController, "dogError")

	if errors.Is(err, model.ErrInvalidDogPage) || errors.Is(err, model.ErrInvalidDogLimit) ||
		errors.Is(err, model.ErrDogNameRequired) || errors.Is(err, model.ErrEmptySubBreedName) {
		ginCtx.AbortWithStatusJSON(http.StatusBadRequest, model.NewErrorResponse("BAD_REQUEST", err.Error()))
		return
	}
	if errors.Is(err, model.ErrDogNameTaken) {
		ginCtx.AbortWithStatusJSON(http.StatusConflict, model.NewErrorResponse("NAME_CONFLICT", "A dog with that name already exists"))
		return
	}
	if errors.Is(err, model.ErrDogNotFound) {
		ginCtx.AbortWithStatusJSON(http.StatusNotFound, model.NewErrorResponse("NOT_FOUND", "Dog not found"))
		return
	}

	log.Error("dog operation failed", "error", err, "path", ginCtx.Request.URL.Path)
	ginCtx.AbortWithStatusJSON(http.StatusInternalServerError, model.NewErrorResponse("INTERNAL_ERROR", "An internal service error occurred"))
}
