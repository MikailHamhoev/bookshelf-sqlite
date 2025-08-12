// bookshelf-sqlite/cli/commands.go
package cli

import (
	"bookshelf-sqlite/models"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

func ExecuteCommand(args []string, db *sql.DB) error {
	cmd, err := ParseCommand(args)
	if err != nil {
		return err
	}

	repo := models.NewBookRepository(db)

	switch cmd.Name {
	case "add":
		return addBook(repo, cmd.Args)
	case "list":
		return listBooks(repo, cmd.Options)
	case "search":
		return searchBooks(repo, cmd.Args)
	case "update":
		return updateBook(repo, cmd.Args)
	case "delete":
		return deleteBook(repo, cmd.Args)
	case "stats":
		return showStats(repo)
	default:
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
}

func addBook(repo *models.BookRepository, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: add <title> <author> [genre]")
	}

	book := &models.Book{
		Title:  args[0],
		Author: args[1],
	}

	if len(args) > 2 {
		book.Genre = args[2]
	}

	if err := repo.AddBook(book); err != nil {
		return err
	}

	fmt.Printf("Added book #%d: %s by %s\n", book.ID, book.Title, book.Author)
	return nil
}

func listBooks(repo *models.BookRepository, options map[string]string) error {
	genreFilter := options["genre"]

	books, err := repo.GetAllBooks(genreFilter)
	if err != nil {
		return err
	}

	if len(books) == 0 {
		fmt.Println("No books found in the library.")
		return nil
	}

	if genreFilter != "" {
		fmt.Printf("Books in genre '%s':\n", genreFilter)
	} else {
		fmt.Println("All books in library:")
	}

	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("%-4s %-30s %-25s %-15s %-6s\n", "ID", "Title", "Author", "Genre", "Read")
	fmt.Println(strings.Repeat("-", 80))

	for _, book := range books {
		readStatus := "No"
		if book.IsRead {
			readStatus = "Yes"
		}

		// Truncate long titles/authors for display
		title := book.Title
		if len(title) > 28 {
			title = title[:25] + "..."
		}
		author := book.Author
		if len(author) > 23 {
			author = author[:20] + "..."
		}

		fmt.Printf("%-4d %-30s %-25s %-15s %-6s\n",
			book.ID, title, author, book.Genre, readStatus)
	}

	fmt.Printf("\nTotal: %d books\n", len(books))
	return nil
}

func searchBooks(repo *models.BookRepository, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: search <query>")
	}

	books, err := repo.SearchBooks(args[0])
	if err != nil {
		return err
	}

	if len(books) == 0 {
		fmt.Printf("No books found matching '%s'\n", args[0])
		return nil
	}

	fmt.Printf("Search results for '%s':\n", args[0])
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("%-4s %-30s %-25s %-15s\n", "ID", "Title", "Author", "Genre")
	fmt.Println(strings.Repeat("-", 80))

	for _, book := range books {
		title := book.Title
		if len(title) > 28 {
			title = title[:25] + "..."
		}
		author := book.Author
		if len(author) > 23 {
			author = author[:20] + "..."
		}

		fmt.Printf("%-4d %-30s %-25s %-15s\n",
			book.ID, title, author, book.Genre)
	}

	fmt.Printf("\nFound: %d books\n", len(books))
	return nil
}

func updateBook(repo *models.BookRepository, args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: update <id> <title> <author>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid book ID: %s", args[0])
	}

	if err := repo.UpdateBook(id, args[1], args[2]); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("book with ID %d not found", id)
		}
		return err
	}

	fmt.Printf("Updated book #%d\n", id)
	return nil
}

func deleteBook(repo *models.BookRepository, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: delete <id>")
	}

	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid book ID: %s", args[0])
	}

	if err := repo.DeleteBook(id); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("book with ID %d not found", id)
		}
		return err
	}

	fmt.Printf("Deleted book #%d\n", id)
	return nil
}

func showStats(repo *models.BookRepository) error {
	stats, err := repo.GetStats()
	if err != nil {
		return err
	}

	fmt.Println("Library Statistics:")
	fmt.Println(strings.Repeat("=", 50))

	fmt.Printf("Total books: %d\n", stats["total_books"])

	readBooks := stats["read_books"].(int)
	unreadBooks := stats["unread_books"].(int)
	totalBooks := stats["total_books"].(int)

	if totalBooks > 0 {
		readPercent := float64(readBooks) / float64(totalBooks) * 100
		fmt.Printf("Read: %d (%.1f%%), Unread: %d (%.1f%%)\n",
			readBooks, readPercent, unreadBooks, 100-readPercent)
	}

	fmt.Printf("Average rating: %.1f/5\n", stats["average_rating"])

	fmt.Println("\nBooks by genre:")
	genreStats := stats["books_by_genre"].(map[string]int)
	for genre, count := range genreStats {
		fmt.Printf("  %-20s: %d\n", genre, count)
	}

	return nil
}
