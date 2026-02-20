package controllers

import (
	"net/http"
	"student-grade-api/database"
	"student-grade-api/models"

	"github.com/gin-gonic/gin"
)

// Create Course
func CreateCourse(c *gin.Context) {
	var course models.Course

	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Create(&course)
	c.JSON(http.StatusOK, course)
}

// Get All Courses
func GetCourses(c *gin.Context) {
	var courses []models.Course
	database.DB.Preload("Teacher").Find(&courses)
	c.JSON(http.StatusOK, courses)
}

// Get Course By ID
func GetCourseByID(c *gin.Context) {
	id := c.Param("id")
	var course models.Course

	if err := database.DB.Preload("Teacher").First(&course, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	c.JSON(http.StatusOK, course)
}
