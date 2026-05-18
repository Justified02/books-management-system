// The purpose of this file is to connect to MySQL
// expose a database object that the rest of the app can use
// central place for configuration

package config

import (
	"fmt"
	"log"

	"github.com/ayoalabi/go-bookstore/pkg/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB // a global DB variable accessible by external packages. GORM database object

// function to connect to MySQL
func ConnectDatabase() {
	dsn := "root:1234@tcp(127.0.0.1:3306)/bookstore?charset=utf8mb4&parseTime=True&loc=Local"

	// open connection
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database")
	}

	// Assign to global DB
	DB = database

	// Auto-migrate Book model
	err = DB.AutoMigrate(&models.Book{})
	if err != nil {
		log.Fatal("Failed to auto-migrate Book model:", err)
	}

	fmt.Println("Database connection established and book table migrated")
}
