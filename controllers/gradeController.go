package controllers

import (
	"net/http"
	"student-grade-api/database"
	"student-grade-api/models"

	"github.com/gin-gonic/gin"
)

// Assign Grade
func CreateGrade(c *gin.Context) {
	var grade models.Grade

	if err := c.ShouldBindJSON(&grade); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Create(&grade)
	c.JSON(http.StatusOK, grade)
}

// Get Grades by Student
func GetGradesByStudent(c *gin.Context) {
	id := c.Param("id")
	var grades []models.Grade

	database.DB.
		Preload("Student").
		Preload("Course").
		Where("student_id = ?", id).
		Find(&grades)

	c.JSON(http.StatusOK, grades)
}

// Calculate GPA
func CalculateGPA(c *gin.Context) {
	id := c.Param("id")

	var grades []models.Grade
	database.DB.
		Where("student_id = ?", id).
		Find(&grades)

	if len(grades) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "No grades found"})
		return
	}

	var total float64
	highest := grades[0].Marks
	lowest := grades[0].Marks

	for _, grade := range grades {
		total += grade.Marks

		if grade.Marks > highest {
			highest = grade.Marks
		}
		if grade.Marks < lowest {
			lowest = grade.Marks
		}
	}

	average := total / float64(len(grades))
	gpa := average / 10

	c.JSON(http.StatusOK, gin.H{
		"student_id":     id,
		"subjects_count": len(grades),
		"average_marks":  average,
		"highest_marks":  highest,
		"lowest_marks":   lowest,
		"gpa":            gpa,
	})
}
