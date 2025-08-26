package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type application struct {
	db     *gorm.DB
	router *gin.Engine
}

func main() {
	router := gin.Default()

	db, err := gorm.Open(sqlite.Open("bill-splitter.db"), &gorm.Config{})
	if err != nil {
		panic("Could not connect to Database")
	}

	app := application{
		db:     db,
		router: router,
	}

	app.routes()
}
