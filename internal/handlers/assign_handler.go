package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Soheil7799/go-bill-splitter/internal/models"
	"github.com/Soheil7799/go-bill-splitter/internal/services"
	"github.com/gin-gonic/gin"
)

type AssignmentHandler struct {
	purchaseDB *models.PurchaseDB
}

func NewAssignmentHandler(purchaseDB *models.PurchaseDB) *AssignmentHandler {
	return &AssignmentHandler{
		purchaseDB: purchaseDB,
	}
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

	// Calculate bill splits
	bills := services.CalculatePerPerson(Persons, Items)

	// Calculate total amount
	totalAmount := services.CalculateTotal(Items)

	// Insert to database - you'll need to get payer name from form or session
	payerName := ctx.PostForm("payer_name") // or get from session/context
	err := h.purchaseDB.InsertPurchase(payerName, time.Now(), totalAmount, bills)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save purchase"})
		return
	}

	// response
	ctx.HTML(http.StatusOK, "bill.tmpl", gin.H{
		"title": "Bill Split Results",
		"bills": bills,
	})
}
