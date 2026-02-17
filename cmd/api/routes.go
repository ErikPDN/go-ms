package main

import (
	"github.com/ErikPDN/go-categories-msvc/cmd/api/controllers"
	"github.com/ErikPDN/go-categories-msvc/internal/repositories"
	"github.com/gin-gonic/gin"
)

func CategoryRoutes(router *gin.Engine) {
	categoryRoute := router.Group("/categories")

	inMemoryCategoryRepo := repositories.NewInMemoryCategoryRepository()

	categoryRoute.POST("/", func(ctx *gin.Context) {
		controllers.CreateCategoryController(ctx, inMemoryCategoryRepo)
	})

	categoryRoute.GET("/", func(ctx *gin.Context) {
		controllers.ListCategoriesController(ctx, inMemoryCategoryRepo)
	})

}
