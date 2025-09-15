package migrations

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func Up(db *sql.DB) error {
	query := `
    CREATE TABLE IF NOT EXISTS blogs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT NOT NULL,
        body TEXT,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );
    `
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create blogs table: %w", err)
	}
	return nil
}

func Down(db *sql.DB) error {
	query := `DROP TABLE IF EXISTS blogs;`
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to drop blogs table: %w", err)
	}
	return nil
}
