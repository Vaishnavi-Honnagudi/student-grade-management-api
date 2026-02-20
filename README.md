# Student Grade Management System API

## Overview
This project is a RESTful API built using Go (Golang) with the Gin framework and GORM ORM.  
It manages students, teachers, courses, grades, and GPA calculation.

The system simulates a university-grade portal where:
- Admin manages users
- Teachers create courses and assign grades
- Students view grades and GPA statistics


## Tech Stack

- Go (Golang)
- Gin (HTTP framework)
- GORM (ORM)
- SQLite (embedded database)


## Architecture

The project follows MVC (Model-View-Controller) architecture:

- Models → Database schema
- Controllers → Business logic
- Routes → API endpoints
- Database → Connection setup


## Database Schema

### User
- ID (Primary Key)
- Name
- Email
- Role (admin / teacher / student)

### Course
- ID (Primary Key)
- Name
- TeacherID (Foreign Key → User.ID)

### Grade
- ID (Primary Key)
- StudentID (Foreign Key → User.ID)
- CourseID (Foreign Key → Course.ID)
- Marks


## Relationships

- One Teacher → Many Courses
- One Student → Many Grades
- One Course → Many Grades

Relationships are handled using GORM foreign keys and Preload for eager loading.


## Features

- Create and manage users
- Create and manage courses
- Assign grades to students
- Retrieve grades by student
- GPA calculation
- Grade statistics (average, highest, lowest)
- Seed data auto-loading


## GPA Calculation

GPA = Average Marks / 10

The system also returns:
- Total subjects
- Highest marks
- Lowest marks


## API Endpoints

### Users
POST /users  
GET /users  
GET /users/:id  

### Courses
POST /courses  
GET /courses  
GET /courses/:id  

### Grades
POST /grades  
GET /grades/student/:id  
GET /students/:id/gpa  


## How to Run

1. Clone repository
2. Run:
   go mod tidy
   go run main.go
3. Server runs at:
   http://localhost:8080


## Seed Data

When database is empty, the system automatically creates:
- 1 Admin
- 1 Teacher
- 1 Student
- 1 Course
- 1 Grade


## Future Enhancements

- JWT Authentication
- Role-based authorization middleware
- Pagination
- Grade analytics dashboard
- PostgreSQL integration