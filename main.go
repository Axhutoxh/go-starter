package main

import (
	"github.com/axhutoxh/go-starter/config"
	handlers "github.com/axhutoxh/go-starter/handlers/users"
	models "github.com/axhutoxh/go-starter/models/users"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.User{})

	r := gin.Default()
	r.POST("/users", handlers.CreateUser)
	r.GET("/users", handlers.GetUsers)

	r.Run(":8080")
}
