package main

import (
	"student-grade-api/database"
	"student-grade-api/models"
	"student-grade-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	// Connect to database
	database.Connect()

	// Auto migrate tables
	database.DB.AutoMigrate(
		&models.User{},
		&models.Course{},
		&models.Grade{},
	)

	// Seed initial sample data (required as per project spec)
	seedData()

	// Initialize Gin router
	r := gin.Default()

	// Health check route
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Student Grade Management API Running",
		})
	})

	// Setup all application routes
	routes.SetupRoutes(r)

	// Start server
	r.Run(":8080")
}

// ------------------
// Seed Data Function
// ------------------

func seedData() {

	var count int64
	database.DB.Model(&models.User{}).Count(&count)

	// Seed only if database is empty
	if count == 0 {

		// Create Users
		admin := models.User{
			Name:  "Admin",
			Email: "admin@university.com",
			Role:  "admin",
		}

		teacher := models.User{
			Name:  "Dr. Smith",
			Email: "teacher@university.com",
			Role:  "teacher",
		}

		student := models.User{
			Name:  "John Doe",
			Email: "student@university.com",
			Role:  "student",
		}

		database.DB.Create(&admin)
		database.DB.Create(&teacher)
		database.DB.Create(&student)

		// Create Course assigned to teacher
		course := models.Course{
			Name:      "Mathematics",
			TeacherID: teacher.ID,
		}

		database.DB.Create(&course)

		// Assign Grade to student
		grade := models.Grade{
			StudentID: student.ID,
			CourseID:  course.ID,
			Marks:     85,
		}

		database.DB.Create(&grade)
	}
}
