# System Design Document
## 1. Architectural Pattern

The project follows MVC architecture:

- Model: Defines database schema using GORM
- Controller: Handles request processing and business logic
- Routes: Maps endpoints to controllers
- Database Layer: Centralized DB connection


## 2. Database Design

Three core entities:

### User
Stores admin, teacher, and student roles.

### Course
Each course belongs to a teacher.

### Grade
Each grade links a student and a course.

Foreign key relationships are enforced via GORM tags.


## 3. Relationship Handling

Relationships are loaded using GORM's Preload feature:

- Preload("Teacher")
- Preload("Student")
- Preload("Course")

This enables eager loading of related entities.


## 4. GPA Algorithm

1. Fetch all grades for a student.
2. Compute total marks.
3. Calculate average.
4. GPA = average / 10.
5. Return grade statistics.

Time Complexity: O(n)


## 5. Seed Data Strategy

Before inserting sample data, the system checks:

database.DB.Model(&User{}).Count(&count)

If count == 0 → seed data inserted.

This prevents duplication.


## 6. Scalability

The system is database-agnostic due to GORM.
SQLite can be replaced with PostgreSQL or MySQL without major changes.


## 7. Error Handling

- Returns 404 when no grades found.
- Returns validation errors for malformed JSON.