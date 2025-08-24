package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Soheil7799/go-bill-splitter/internal/models"
	"github.com/Soheil7799/go-bill-splitter/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("./web/templates/**/*")

	// Name input
	var Persons []models.Payee
	router.GET("/", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "main.tmpl", gin.H{
			"title": "Add payee name",
		})
	})

	router.POST("/", func(ctx *gin.Context) {
		var new models.Payee
		new.Name = ctx.PostForm("payee_name")
		Persons = append(Persons, new)
		ctx.HTML(http.StatusOK, "main.tmpl", gin.H{
			"title":   "Add payee name",
			"persons": Persons,
		})
	})

	// Item input
	router.GET("/form", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "input.tmpl", gin.H{
			"title": "Input list",
		})
	})

	var Items []models.Item
	router.POST("/form", func(ctx *gin.Context) {
		var new models.Item
		var err error
		new.Price, err = strconv.ParseFloat(ctx.PostForm("item_price"), 64)
		if err != nil {
			// here will be the error template with appropiate message for broken conversion
			panic("could not change the price")
		}

		new.Name = ctx.PostForm("item_name")
		new.Split = 0
		new.OriginalPrice = new.Price
		Items = append(Items, new)

		// fmt.Printf("Received name: '%s'\n", new.Name)
		// fmt.Printf("Received price string: '%f'\n", new.Price)

		ctx.HTML(http.StatusOK, "input.tmpl", gin.H{
			"title": "Add Grocery Items",
			"items": Items,
			"total": services.CalculateTotal(Items),
		})
	})

	// item assingment
	router.GET("/assign", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "assign.tmpl", gin.H{
			"title":   "Share assignment",
			"items":   Items,
			"persons": Persons,
		})
	})

	router.POST("/assign", func(ctx *gin.Context) {
		// Data read
		for itemIndex := 0; itemIndex < len(Items); itemIndex++ {
			for personIndex := 0; personIndex < len(Persons); personIndex++ {
				checkboxName := fmt.Sprintf("item_%d_person_%d", itemIndex, personIndex)
				value := ctx.PostForm(checkboxName)
				if value == "1" {
					Items[itemIndex].Split++
					Persons[personIndex].Items = append(Persons[personIndex].Items, &Items[itemIndex])
					// fmt.Printf("Person %d should pay for item %d\n", personIndex, itemIndex)
				}
			}
		}
		// response
		ctx.HTML(http.StatusOK, "bill.tmpl", gin.H{
			"title": "Bill Split Results",
			"bills": services.CalculatePerPerson(Persons, Items),
		})
	})

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})
	router.Run()
}
