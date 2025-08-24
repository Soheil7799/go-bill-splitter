package main

import (
	"net/http"
	"strconv"

	"github.com/Soheil7799/go-bill-splitter/internal/models"
	"github.com/Soheil7799/go-bill-splitter/internal/services"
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

	var Items []models.Item
	router.POST("/submit", func(ctx *gin.Context) {
		var new models.Item
		var err error
		new.Price, err = strconv.ParseFloat(ctx.PostForm("item_price"), 64)
		if err != nil {
			// here will be the error template with appropiate message for broken conversion
			panic("could not change the price")
		}

		new.Name = ctx.PostForm("item_name")
		Items = append(Items, new)

		// fmt.Printf("Received name: '%s'\n", new.Name)
		// fmt.Printf("Received price string: '%f'\n", new.Price)

		ctx.HTML(http.StatusOK, "input.tmpl", gin.H{
			"title": "Add Grocery Items",
			"items": Items,
			"total": services.CalculateTotal(Items),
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
