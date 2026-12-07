package config

import (
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

var (
	dbInstance   *sql.DB
	connectionMu sync.Mutex
)

// Dbconnection initializes the PostgreSQL pool if needed and checks it with Ping.
func Dbconnection() (*sql.DB, error) {
	connectionMu.Lock()
	defer connectionMu.Unlock()

	if dbInstance != nil {
		if err := dbInstance.Ping(); err == nil {
			return dbInstance, nil
		}
		_ = dbInstance.Close()
		dbInstance = nil
	}

	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	connectionString := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.DbHost, cfg.DbUser, cfg.DbPassword, cfg.DbName, cfg.DbPort, cfg.SSLmode)

	const maxRetries = 3
	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err := sql.Open("postgres", connectionString)
		if err == nil {
			db.SetMaxOpenConns(18)
			db.SetMaxIdleConns(8)
			db.SetConnMaxLifetime(2 * time.Minute)
			db.SetConnMaxIdleTime(15 * time.Second)
			err = db.Ping()
			if err == nil {
				dbInstance = db
				log.Printf("Connected to PostgreSQL database %q on %s:%s", cfg.DbName, cfg.DbHost, cfg.DbPort)
				return dbInstance, nil
			}
			_ = db.Close()
		}
		if attempt < maxRetries {
			log.Printf("Database connection attempt %d/%d failed: %v", attempt, maxRetries, err)
			time.Sleep(time.Duration(attempt*500) * time.Millisecond)
		}
	}
	return nil, fmt.Errorf("failed to connect to PostgreSQL after %d attempts: %w", maxRetries, err)
}

// CloseDB closes the connection pool during application shutdown.
func CloseDB() {
	connectionMu.Lock()
	defer connectionMu.Unlock()
	if dbInstance != nil {
		if err := dbInstance.Close(); err != nil {
			log.Printf("Error closing database connection: %v", err)
		}
		dbInstance = nil
	}
}

// ReadDbConnection builds a PostgreSQL connection string from the environment/.env.
func ReadDbConnection() string {
	cfg, err := LoadConfig()
	if err != nil {
		log.Printf("cannot load database config: %v", err)
		return ""
	}
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.DbHost, cfg.DbUser, cfg.DbPassword, cfg.DbName, cfg.DbPort, cfg.SSLmode)
}
