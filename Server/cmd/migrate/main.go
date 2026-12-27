// Command migrate creates / updates the database tables.
//
//	go run ./cmd/migrate
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/config"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Configuration error: ", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer db.Close()

	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "migrations"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	if err := database.Migrate(ctx, db, dir); err != nil {
		log.Fatal("Migration error: ", err)
	}

	log.Println("database is up to date")
}
