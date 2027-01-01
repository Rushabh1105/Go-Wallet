package main

import (
	"log"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/config"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/database"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/logger"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/middleware"
	userHandler "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/handler"
	walletHandler "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/handler"
	userRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	walletRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
	userService "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/service"
	walletService "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/service"
	ledgerRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/repository"
	// ledgerService "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/service"
	transactionRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/repository"
	transactionService "github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/service"
	transactionHandler "github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/handler"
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
	walletRepo := walletRepository.NewMySQLWalletRepository(db)
	ledgerRepo := ledgerRepository.NewMySQLLedgerRepository(db)
	transactionRepo := transactionRepository.NewMySQLTransactionRepository(db)
	userService := userService.NewUserService(db, userRepo, walletRepo)
	walletService := walletService.NewWalletService(walletRepo)
	// ledgerService := ledgerService.NewLedgerService(ledgerRepo, walletRepo, userRepo)
	transactionService := transactionService.NewTransactionService(db, transactionRepo, userRepo, walletRepo, ledgerRepo)
	userHandler := userHandler.NewUserHandler(userService)
	walletHandler := walletHandler.NewWalletHandler(walletService)
	transactionHandler := transactionHandler.NewTransactionHandler(transactionService)

	// 2. Setup gin router
	r := gin.New()
	r.Use(gin.Recovery())

	// Error middleware
	r.Use(middleware.ErrorHandler())

	v1 := r.Group("/api/v1")
	users := v1.Group("/users")
	{
		users.POST("/register", userHandler.Register)
		users.POST("/login", userHandler.Longin)
		users.POST("", userHandler.Register)
		users.GET("/:id", userHandler.GetProfile)
		users.PUT("/:id", userHandler.UpdateProfile)
	}

	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/users/me", userHandler.GetMe)
		protected.DELETE("/users/me", userHandler.DeleteMe)
		protected.GET("/wallet/me", walletHandler.GetWalletByUserID)
		protected.POST("/transactions/transfer", transactionHandler.Transfer)
		protected.GET("/transactions/history", transactionHandler.GetHistory)
	}

	// Start server
	logger.Log.Info("Server running on port 8080")

	if err := r.Run(":8080"); err != nil {
		logger.Log.Error("Server failed to run: ", "error", err)
	}

}
