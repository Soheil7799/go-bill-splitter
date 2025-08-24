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

func CalculatePerPerson(persons []models.Payee, items []models.Item) []models.Bill {
	var result []models.Bill
	for _, person := range persons {
		var bill models.Bill
		var newItem models.Item

		var total float64
		bill.PersonName = person.Name
		for _, item := range items {
			isFound := false
			// search for all items in person items
			for _, pItem := range person.Items {
				newItem.OriginalPrice = item.OriginalPrice
				// if item is found we split the price and add
				if item.Name == pItem.Name {
					isFound = true
					newItem.Name = item.Name
					newItem.Price = item.Price / float64(item.Split)
					total += newItem.Price
					bill.Items = append(bill.Items, newItem)
					break
				}
			}
			// if not found we add with 0 price
			if !isFound {
				isFound = true
				newItem.Name = item.Name
				newItem.Price = 0
				bill.Items = append(bill.Items, newItem)
			}

		}
		bill.Total = total

		result = append(result, bill)
	}
	return result
}
