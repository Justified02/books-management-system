package main

import (
	"github.com/ayoalabi/go-bookstore/pkg/config"
)

func main() {
	// connect to database
	config.ConnectDatabase()
}
