package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	repositories "github.com/ErikPDN/go-categories-msvc/internal/repositories"
	use_cases "github.com/ErikPDN/go-categories-msvc/internal/use-cases"
)

func ListCategoriesController(ctx *gin.Context, repo repositories.ICategoryRepository) {
	useCase := use_cases.NewListCategoriesUseCase(repo)
	categories, err := useCase.Execute()

	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    categories,
	})
}
