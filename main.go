// bookshelf-sqlite/main.go
package main

import (
	"bookshelf-sqlite/cli"
	"bookshelf-sqlite/database"
	"fmt"
	"log"
	"os"
)

func main() {
	// Initialize database connection
	db, err := database.InitDB("bookshelf.db")
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Parse and execute CLI commands
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	if err := cli.ExecuteCommand(os.Args[1:], db); err != nil {
		log.Fatal("Error:", err)
	}
}

func printUsage() {
	fmt.Println(`BookShelf - SQLite Book Manager

Usage:
  bookshelf <command> [arguments]

Commands:
  add <title> <author> [genre]      Add a new book
  list [--genre=<genre>]            List all books (filter by genre)
  search <query>                    Search books by title or author
  update <id> <title> <author>      Update a book
  delete <id>                       Delete a book
  stats                             Show library statistics

Examples:
  bookshelf add "The Go Programming Language" "Alan Donovan" "Programming"
  bookshelf list
  bookshelf list --genre=Programming
  bookshelf search "Go"
  bookshelf update 1 "New Title" "New Author"
  bookshelf delete 3
  bookshelf stats`)
}
