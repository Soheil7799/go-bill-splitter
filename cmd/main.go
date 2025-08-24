package main

import (
	"net/http"

	"github.com/Soheil7799/go-bill-splitter/internal/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("./web/templates/**/*")
	ph := handlers.NewPersonHandler()
	ih := handlers.NewItemHandler()
	ah := handlers.NewAssignmentHandler()

	router.GET("/people", ph.ShowPersons)
	router.POST("/people", ph.AddPerson)

	router.GET("/items", ih.ShowItems)
	router.POST("/items", ih.AddItem)

	router.GET("/assign", ah.ShowAssignment)
	router.POST("/assign", ah.CalculateAssignments)

	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/people")
	})

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})
	router.Run()
}
