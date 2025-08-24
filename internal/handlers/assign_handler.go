package handlers

import (
	"fmt"
	"net/http"

	"github.com/Soheil7799/go-bill-splitter/internal/services"
	"github.com/gin-gonic/gin"
)

type AssignmentHandler struct{}

func NewAssignmentHandler() *AssignmentHandler {
	return &AssignmentHandler{}
}

func (h *AssignmentHandler) ShowAssignment(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "assign.tmpl", gin.H{
		"title":   "Share assignment",
		"items":   Items,
		"persons": Persons,
	})
}

func (h *AssignmentHandler) CalculateAssignments(ctx *gin.Context) {
	for itemIndex := 0; itemIndex < len(Items); itemIndex++ {
		for personIndex := 0; personIndex < len(Persons); personIndex++ {
			checkboxName := fmt.Sprintf("item_%d_person_%d", itemIndex, personIndex)
			value := ctx.PostForm(checkboxName)
			if value == "1" {
				Items[itemIndex].Split++
				Persons[personIndex].Items = append(Persons[personIndex].Items, &Items[itemIndex])
			}
		}
	}
	// response
	ctx.HTML(http.StatusOK, "bill.tmpl", gin.H{
		"title": "Bill Split Results",
		"bills": services.CalculatePerPerson(Persons, Items),
	})
}
