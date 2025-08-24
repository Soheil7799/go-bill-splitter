// Package handlers provides HTTP handlers for person-related operations.
package handlers

import (
	"net/http"

	"github.com/Soheil7799/go-bill-splitter/internal/models"
	"github.com/gin-gonic/gin"
)

var Persons []models.Payee

type PersonHandler struct{}

func NewPersonHandler() *PersonHandler {
	return &PersonHandler{}
}

func (h *PersonHandler) ShowPersons(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "main.tmpl", gin.H{
		"title": "Add payee name",
	})
}

func (h *PersonHandler) AddPerson(ctx *gin.Context) {
	var new models.Payee
	new.Name = ctx.PostForm("payee_name")
	Persons = append(Persons, new)
	ctx.HTML(http.StatusOK, "main.tmpl", gin.H{
		"title":   "Add payee name",
		"persons": Persons,
	})
}
