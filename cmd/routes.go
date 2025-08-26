package main

import (
	"net/http"

	"github.com/Soheil7799/go-bill-splitter/internal/handlers"
	"github.com/gin-gonic/gin"
)

func (app *application) routes() {
	app.router.LoadHTMLGlob("./web/templates/**/*")

	ph := handlers.NewPersonHandler()
	ih := handlers.NewItemHandler()
	ah := handlers.NewAssignmentHandler()

	app.router.GET("/people", ph.ShowPersons)
	app.router.POST("/people", ph.AddPerson)

	app.router.GET("/items", ih.ShowItems)
	app.router.POST("/items", ih.AddItem)

	app.router.GET("/assign", ah.ShowAssignment)
	app.router.POST("/assign", ah.CalculateAssignments)

	app.router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/people")
	})

	app.router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})
	app.router.Run()
}
