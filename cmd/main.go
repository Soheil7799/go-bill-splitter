package main

import (
	"log"
	"net/http"

	"github.com/Soheil7799/go-bill-splitter/internal/handlers"
	"github.com/Soheil7799/go-bill-splitter/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type application struct {
	db     *models.PurchaseDB
	router *gin.Engine
}

func main() {
	// Initialize database
	db, err := gorm.Open(sqlite.Open("bill-splitter.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Could not connect to Database:", err)
	}

	// Auto-migrate the schema
	err = db.AutoMigrate(&models.Purchase{})
	if err != nil {
		log.Fatal("Could not migrate database:", err)
	}

	// Create PurchaseDB instance
	purchaseDB := &models.PurchaseDB{DB: db}

	// Initialize router
	router := gin.Default()

	// Create application instance
	app := &application{
		db:     purchaseDB,
		router: router,
	}

	// Setup routes
	app.routes()

	// Start server
	log.Println("Starting server on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Could not start server:", err)
	}
}

func (app *application) routes() {
	app.router.LoadHTMLGlob("./web/templates/**/*")

	ph := handlers.NewPersonHandler()
	ih := handlers.NewItemHandler()
	ah := handlers.NewAssignmentHandler(app.db)
	rh := handlers.NewResetHandler()

	app.router.GET("/people", ph.ShowPersons)
	app.router.POST("/people", ph.AddPerson)

	app.router.GET("/items", ih.ShowItems)
	app.router.POST("/items", ih.AddItem)

	app.router.GET("/assign", ah.ShowAssignment)
	app.router.POST("/assign", ah.CalculateAssignments)

	app.router.GET("/reset", rh.ClearSession)

	app.router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/people")
	})

	app.router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})
}
