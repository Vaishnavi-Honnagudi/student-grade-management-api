package database

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	database, err := gorm.Open(sqlite.Open("student.db"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	DB = database
}
