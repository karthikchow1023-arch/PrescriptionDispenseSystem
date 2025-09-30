package models

// PrescriptionItem represents a specific medicine item in a prescription
type PrescriptionItem struct {
	// ID of the prescription item
	ID uint `json:"id" example:"1"`

	// Foreign key referring to the Prescription
	PrescriptionID uint `json:"prescription_id" example:"1"`

	// Foreign key referring to the Medicine
	MedicineID uint `json:"medicine_id" example:"1"`

	// Quantity of the medicine in this prescription item
	Quantity int `json:"quantity" example:"2"`
}
