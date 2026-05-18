package models

import (
	//"github.com/ayoalabi/go-bookstore/pkg/config"
	"gorm.io/gorm"
)

// Book represents the structure of a book in our database
type Book struct {
	gorm.Model 	// Adds ID, CreatedAt, UpdatedAt, DeletedAt fields automatically
	Name	string	`gorm:"type:varchar(100)" json:"name"` 	// Name of the book
	Author	string	`gorm:"type:varchar(100)" json:"author"`	// Author of the book
}

