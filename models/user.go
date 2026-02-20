package models

type User struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"` // admin, teacher, student
}
