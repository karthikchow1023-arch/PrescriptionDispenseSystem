package models

// Medicine represents a medicine in the inventory
type Medicine struct {
	// ID of the medicine
	ID uint `json:"id" example:"1"`

	// Name of the medicine
	Name string `json:"name" example:"Paracetamol"`

	// Dosage form of the medicine (e.g., Tablet, Syrup)
	DosageForm string `json:"dosage_form" example:"Tablet"`

	// Quantity of the medicine in stock
	StockQuantity int `json:"stock_quantity" example:"50"`
}
