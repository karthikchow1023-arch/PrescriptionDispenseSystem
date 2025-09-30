package models

// Prescription represents a prescription record for a patient
type Prescription struct {
	// ID of the prescription
	ID uint `json:"id" example:"1"`

	// Name of the patient
	PatientName string `json:"patient_name" example:"Alice"`

	// Name of the prescribed medicine
	MedicineName string `json:"medicine_name" example:"Paracetamol"`

	// Dosage of the medicine (e.g., 500mg)
	Dosage string `json:"dosage" example:"500mg"`

	// Quantity prescribed
	Quantity int `json:"quantity" example:"10"`
}
