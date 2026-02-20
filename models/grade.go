package models

type Grade struct {
	ID        uint    `gorm:"primaryKey"`
	StudentID uint    `json:"student_id"`
	CourseID  uint    `json:"course_id"`
	Marks     float64 `json:"marks"`

	Student User   `gorm:"foreignKey:StudentID"`
	Course  Course `gorm:"foreignKey:CourseID"`
}
