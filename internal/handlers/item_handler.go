package handlers

import (
	"net/http"
	"strconv"

	"github.com/Soheil7799/go-bill-splitter/internal/models"
	"github.com/Soheil7799/go-bill-splitter/internal/services"
	"github.com/gin-gonic/gin"
)

var Items []models.Item

type ItemHandler struct{}

func NewItemHandler() *ItemHandler {
	return &ItemHandler{}
}

func (h *ItemHandler) ShowItems(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "input.tmpl", gin.H{
		"title": "Input list",
	})
}

func (h *ItemHandler) AddItem(ctx *gin.Context) {
	var new models.Item
	var err error
	new.Price, err = strconv.ParseFloat(ctx.PostForm("item_price"), 64)
	if err != nil {
		panic("could not change the price")
	}

	new.Name = ctx.PostForm("item_name")
	new.Split = 0
	new.OriginalPrice = new.Price
	Items = append(Items, new)

	ctx.HTML(http.StatusOK, "input.tmpl", gin.H{
		"title": "Add Grocery Items",
		"items": Items,
		"total": services.CalculateTotal(Items),
	})
}
