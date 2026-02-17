package main

import "github.com/gin-gonic/gin"

func main() {
	router := gin.Default()
	router.GET("/healthy", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"success": true,
		})
	})
	CategoryRoutes(router)
	router.Run()
}
