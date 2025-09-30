package models

// User represents a system user (admin, doctor, pharmacist)
type User struct {
	// ID of the user
	ID uint `json:"id" example:"1"`

	// Full name of the user
	Name string `json:"name" example:"John Doe"`

	// Email address of the user
	Email string `json:"email" example:"john@example.com"`

	// Role of the user: admin, doctor, or pharmacist
	Role string `json:"role" example:"admin"`

	// Password for authentication
	Password string `json:"password" example:"strongpassword123"`
}
