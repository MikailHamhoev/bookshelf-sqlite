// bookshelf-sqlite/database/migrations.go
package database

import (
	"database/sql"
)

func RunMigrations(db *sql.DB) error {
	// Create books table if it doesn't exist
	query := `
	CREATE TABLE IF NOT EXISTS books (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		author TEXT NOT NULL,
		genre TEXT,
		year_published INTEGER,
		pages INTEGER,
		is_read BOOLEAN DEFAULT FALSE,
		rating INTEGER CHECK (rating >= 0 AND rating <= 5),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE INDEX IF NOT EXISTS idx_books_genre ON books(genre);
	CREATE INDEX IF NOT EXISTS idx_books_author ON books(author);
	CREATE INDEX IF NOT EXISTS idx_books_title ON books(title);
	`

	_, err := db.Exec(query)
	return err
}
