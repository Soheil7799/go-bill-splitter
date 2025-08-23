package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("./web/templates/**/*")
	router.GET("/input", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "input.tmpl", gin.H{
			"title": "Input list",
		})
	})
	router.POST("/submit", func(ctx *gin.Context) {
		price := ctx.PostForm("item_price")
		name := ctx.PostForm("item_name")

		ctx.HTML(http.StatusOK, "input.tmpl", gin.H{
			"title":           "Add Grocery Items",
			"submitted_item":  name,
			"submitted_price": price,
		})
	})
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Hello From Go gin",
		})
	})

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})
	router.Run()
}
