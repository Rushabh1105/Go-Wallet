package main

import (
	"log"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/config"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/database"
	userHandler "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/handler"
	userRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	userService "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/service"
	"github.com/gin-gonic/gin"
)

func main() {

	log.Println("Starting monolith application...")

	// Load the configuration
	cfg := config.LoadConfig()

	// Connect to database with retry
	db, err := database.ConnectWithRetry(cfg.DBDSN)

	if err != nil {
		log.Fatalf("Critical error: could not connect to database after retries: %v", err)
	}

	defer db.Close()

	log.Println("Application successfully initialize...")

	// 1. initiate layer
	userRepo := userRepository.NewMySQLUserRepository(db)
	userService := userService.NewUserService(userRepo)
	userHandler := userHandler.NewUserHandler(userService)

	// 2. Setup gin router
	r := gin.Default()

		// Routes
	r.POST("/api/v1/users", userHandler.Register)
	r.GET("/api/v1/users/:id", userHandler.GetProfile)
	r.PUT("/api/v1/users/:id", userHandler.UpdateProfile)

	// Start server
	log.Println("Server running on port 8080")
	log.Println("Application successfully initialize...")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed to run: %v", err)
	}


}