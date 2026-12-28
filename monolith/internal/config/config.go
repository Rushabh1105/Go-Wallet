package config

import (
	"os"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/logger"
	"github.com/joho/godotenv"
)

type Config struct {
	DBDSN string
}

func LoadConfig() *Config {
	// Load file .env if present

	if err := godotenv.Load(); err != nil {
		logger.Log.Error("Warning: .env file not found in environment")
	}

	dsn := os.Getenv("DB_USER") + ":" +
    os.Getenv("DB_PASSWORD") +
    "@tcp(" + os.Getenv("DB_HOST") + ":" +
    os.Getenv("DB_PORT") +
    ")/" + os.Getenv("DB_NAME") + "?parseTime=true"

	return &Config{
		DBDSN: dsn,
	}

}