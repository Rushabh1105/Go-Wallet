package main

import (
	"log"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/config"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/database"
	ledgerRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/repository"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/logger"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/middleware"
	userHandler "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/handler"
	userRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	userService "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/service"
	walletHandler "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/handler"
	walletRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
	walletService "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/service"

	// ledgerService "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/service"
	transactionHandler "github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/handler"
	transactionRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/repository"
	transactionService "github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/service"
	"github.com/gin-gonic/gin"
	_ "github.com/Rushabh1105/Go-Wallet/monolith/docs"
swaggerFiles "github.com/swaggo/files"
ginSwagger "github.com/swaggo/gin-swagger"
)

// @title			GoWallet Monolith API
// @version 		1.0
// @description 	API documentation for GoWallet
// @termOfService 	http://swagger.io/terms

// @contact.name	API Support
// @contact.email 	support@gowallet.com
// @host			localhost:8080
// @basepath		/api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization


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

	// swagger doc
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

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
