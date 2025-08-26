package models

import (
	"encoding/json"
	"time"

	_ "gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Purchase struct {
	gorm.Model
	PayerName    string    `gorm:"not null" json:"payer_name"`    // Person who paid
	PurchaseDate time.Time `gorm:"not null" json:"purchase_date"` // When the purchase happened
	TotalAmount  float64   `gorm:"not null" json:"total_amount"`  // Total of the purchase
	SplitDetails string    `gorm:"type:text" json:"-"`            // JSON string stored in DB

	// This field is for temporary use only, not stored in DB - stores output of CalculatePerPerson
	SplitDetailsTemp []Bill `gorm:"-" json:"split_details"`
}

type PurchaseDB struct {
	DB *gorm.DB // Changed from 'db' to 'DB' to be exported
}

// Functions to help json <-> text conversion in gorm

// BeforeSave - Convert SplitDetailsTemp to JSON string before saving to DB
func (p *Purchase) BeforeSave(tx *gorm.DB) error {
	if p.SplitDetailsTemp != nil {
		splitJSON, err := json.Marshal(p.SplitDetailsTemp)
		if err != nil {
			return err
		}
		p.SplitDetails = string(splitJSON)
	}
	return nil
}

// AfterFind - Convert JSON string back to SplitDetailsTemp after loading from DB
func (p *Purchase) AfterFind(tx *gorm.DB) error {
	if p.SplitDetails != "" {
		var splitDetails []Bill
		err := json.Unmarshal([]byte(p.SplitDetails), &splitDetails)
		if err != nil {
			return err
		}
		p.SplitDetailsTemp = splitDetails
	}
	return nil
}

// InsertPurchase - Insert a new purchase record to the database
func (pdb *PurchaseDB) InsertPurchase(payerName string, purchaseDate time.Time, totalAmount float64, splitDetails []Bill) error {
	purchase := &Purchase{
		PayerName:        payerName,
		PurchaseDate:     purchaseDate,
		TotalAmount:      totalAmount,
		SplitDetailsTemp: splitDetails,
	}

	result := pdb.DB.Create(purchase) // Changed from pdb.db to pdb.DB
	return result.Error
}

// GetAllPurchases - Read all purchase records from the database
func (pdb *PurchaseDB) GetAllPurchases() ([]Purchase, error) {
	var purchases []Purchase
	result := pdb.DB.Find(&purchases) // Changed from pdb.db to pdb.DB
	return purchases, result.Error
}
