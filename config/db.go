package config

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// This function will handle the database connection logic
	// For example, you can use GORM or any other ORM to connect to your database
	// Here is a placeholder for the actual implementatio

	dsn := "host=localhost user=postgres password=nopassword dbname=demo port=5432 sslmode=disable"

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	DB = database
}
