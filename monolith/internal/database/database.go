package database

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectWithRetry(dsn string) (*sql.DB, error) {
	var db *sql.DB
	var err error
	maxRetries := 5
	backOff := 2 * time.Second

	for i := 1; i <= maxRetries; i++ {
		log.Printf("Connecting to database (Attempt: %d/%d)...", i, maxRetries)

		db, err = sql.Open("mysql", dsn)

		if err == nil {
			// Make sure connection is alive
			err = db.Ping()
			if err == nil {
				log.Printf("Successfully connected to the database...")
				// Setup maximum connections
				db.SetMaxOpenConns(25)
				db.SetConnMaxIdleTime(10)
				db.SetConnMaxLifetime(5 * time.Minute)

				return db, nil
			}
		}

	}

	log.Printf("Database connection failed: %v. Retrying in %v...", err, backOff)
	time.Sleep(backOff)

	return nil, err
}
