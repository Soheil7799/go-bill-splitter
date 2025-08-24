// Package models contains data structures for bill splitting application.
package models

type Item struct {
	Name          string
	OriginalPrice float64
	Price         float64
	Split         int
}

type Payee struct {
	Name     string
	Items    []*Item
	NumItems int
}

type Bill struct {
	PersonName string
	Total      float64
	Items      []Item
}
