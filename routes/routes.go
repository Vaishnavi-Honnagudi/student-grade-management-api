package routes

import (
	"student-grade-api/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	r.POST("/users", controllers.CreateUser)
	r.GET("/users", controllers.GetUsers)
	r.GET("/users/:id", controllers.GetUserByID)

	r.POST("/courses", controllers.CreateCourse)
	r.GET("/courses", controllers.GetCourses)
	r.GET("/courses/:id", controllers.GetCourseByID)

	r.POST("/grades", controllers.CreateGrade)
	r.GET("/grades/student/:id", controllers.GetGradesByStudent)
	r.GET("/students/:id/gpa", controllers.CalculateGPA)
}
