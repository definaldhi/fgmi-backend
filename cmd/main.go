package main

import (
	"fgmi-backend/config"
	"fgmi-backend/internal/routes"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	config.ConnectDatabase()

	r := gin.Default()
	routes.SetupRoutes(r)

	log.Println("Server running on :8080")
	r.Run(":8080")
}
