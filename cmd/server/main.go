package main

import (
	"fmt"
	"log"

	"smart-security-residence-backend/internal/config"
	"smart-security-residence-backend/internal/database"
	"smart-security-residence-backend/internal/routes"
	"smart-security-residence-backend/internal/services"
)

func main() {
	cfg := config.LoadConfig()

	database.ConnectDatabase(cfg)

	services.InitFirebase(cfg)

	router := routes.SetupRouter(cfg)

	serverAddress := fmt.Sprintf(":%s", cfg.AppPort)

	fmt.Println("Server running on port", cfg.AppPort)

	if err := router.Run(serverAddress); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
