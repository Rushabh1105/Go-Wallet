package main

import (
	"log"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/config"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/database"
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
}