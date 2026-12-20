package main

import (
	"log"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/config"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/database"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/logger"
	userHandler "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/handler"
	userRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	userService "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/service"
	"github.com/gin-gonic/gin"
)

func main() {
	logger.InitLogger()
	logger.Log.Info("Starting monolith application...")

	// Load the configuration
	cfg := config.LoadConfig()

	// Connect to database with retry
	db, err := database.ConnectWithRetry(cfg.DBDSN)

	if err != nil {
		logger.Log.Error("Critical error: could not connect to database after retries: ", "error", err)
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
	logger.Log.Info("Server running on port 8080")

	if err := r.Run(":8080"); err != nil {
		logger.Log.Error("Server failed to run: ", "error", err)
	}

}
