package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type DogController interface {
	GetDogs(ginCtx *gin.Context)
	CreateDog(ginCtx *gin.Context)
	UpdateByName(ginCtx *gin.Context)
	DeleteByName(ginCtx *gin.Context)
}

func (c *Controller) GetDogs(ginCtx *gin.Context) {
}

func (c *Controller) CreateDog(ginCtx *gin.Context) {
	ginCtx.Status(http.StatusNotImplemented)
}

func (c *Controller) UpdateByName(ginCtx *gin.Context) {
	ginCtx.Status(http.StatusNotImplemented)
}

func (c *Controller) DeleteByName(ginCtx *gin.Context) {
	ginCtx.Status(http.StatusNotImplemented)
}
