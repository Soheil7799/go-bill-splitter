// Package services contains functions to help the main functionality !
package services

import "github.com/Soheil7799/go-bill-splitter/internal/models"

func CalculateTotal(items []models.Item) float64 {
	var total float64
	for _, item := range items {
		total += item.Price
	}
	return total
}
