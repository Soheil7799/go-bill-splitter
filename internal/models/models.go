package models

type Item struct {
	Name  string
	Price float64
}

type Payee struct {
	Name     string
	Items    Item
	NumItems int
}
