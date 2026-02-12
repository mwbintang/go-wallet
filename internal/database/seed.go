package database

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/google/uuid"
)

func RunSeed(db *sql.DB) {
	ctx := context.Background()

	log.Println("🌱 Running seed...")

	// Create user
	userID := uuid.New()
	walletID := uuid.New()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	_, err = tx.Exec(`
		INSERT INTO users (id, name, email, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (email) DO NOTHING
	`,
		userID,
		"John Doe",
		"john@example.com",
		time.Now(),
		time.Now(),
	)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	_, err = tx.Exec(`
		INSERT INTO wallets (id, user_id, balance, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO NOTHING
	`,
		walletID,
		userID,
		1000.00,
		time.Now(),
		time.Now(),
	)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Seed completed")
}
