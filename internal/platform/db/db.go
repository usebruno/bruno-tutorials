package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

func New(dbPath string) (*sql.DB, error) {
	if dbPath == "" {
		// Default to a local file
		wd, _ := os.Getwd()
		dbPath = filepath.Join(wd, "doggy_daycare.db")
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func RunMigrations(db *sql.DB) error {
	// Simple schema migration for the tutorial
	schema := `
	CREATE TABLE IF NOT EXISTS dogs (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		breed TEXT,
		owner_id TEXT,
		birthdate TEXT,
		notes TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS stays (
		stay_id TEXT PRIMARY KEY,
		dog_id TEXT NOT NULL,
		check_in_at DATETIME,
		check_out_at DATETIME,
		status TEXT,
		notes TEXT,
		FOREIGN KEY(dog_id) REFERENCES dogs(id)
	);

	CREATE TABLE IF NOT EXISTS friendships (
		dog_id_1 TEXT NOT NULL,
		dog_id_2 TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (dog_id_1, dog_id_2),
		FOREIGN KEY(dog_id_1) REFERENCES dogs(id),
		FOREIGN KEY(dog_id_2) REFERENCES dogs(id)
	);

	CREATE TABLE IF NOT EXISTS posts (
		post_id TEXT PRIMARY KEY,
		dog_id TEXT NOT NULL,
		content TEXT,
		media_url TEXT,
		type TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(dog_id) REFERENCES dogs(id)
	);
	`
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	return nil
}
