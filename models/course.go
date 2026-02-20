package models

type Course struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `json:"name"`
	TeacherID uint   `json:"teacher_id"`

	Teacher User `gorm:"foreignKey:TeacherID"`
}
