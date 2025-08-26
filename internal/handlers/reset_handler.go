package handlers

import (
	"net/http"

	"github.com/Soheil7799/go-bill-splitter/internal/models"
	"github.com/gin-gonic/gin"
)

type ResetHandler struct{}

func NewResetHandler() *ResetHandler {
	return &ResetHandler{}
}

func (h *ResetHandler) ClearSession(ctx *gin.Context) {
	// Clear global variables
	Items = []models.Item{}
	Persons = []models.Payee{}

	// Redirect to main page
	ctx.Redirect(http.StatusFound, "/people")
}
