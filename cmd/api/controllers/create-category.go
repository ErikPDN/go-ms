package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ErikPDN/go-categories-msvc/internal/repositories"
	use_cases "github.com/ErikPDN/go-categories-msvc/internal/use-cases"
)

type createCategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

func CreateCategoryController(ctx *gin.Context, repo repositories.ICategoryRepository) {
	var body createCategoryRequest

	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	useCase := use_cases.NewCreateCategoryUseCase(repo)
	err := useCase.Execute(body.Name)

	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
	})
}
