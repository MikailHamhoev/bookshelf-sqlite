// bookshelf-sqlite/models/book.go
package models

import (
	"database/sql"
	"time"
)

type Book struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	Author        string    `json:"author"`
	Genre         string    `json:"genre,omitempty"`
	YearPublished int       `json:"year_published,omitempty"`
	Pages         int       `json:"pages,omitempty"`
	IsRead        bool      `json:"is_read"`
	Rating        int       `json:"rating,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) AddBook(book *Book) error {
	query := `
	INSERT INTO books (title, author, genre, year_published, pages, is_read, rating)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := r.db.Exec(query,
		book.Title,
		book.Author,
		book.Genre,
		book.YearPublished,
		book.Pages,
		book.IsRead,
		book.Rating,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	book.ID = int(id)
	return nil
}

func (r *BookRepository) GetAllBooks(genreFilter string) ([]Book, error) {
	var query string
	var args []interface{}

	if genreFilter != "" {
		query = `SELECT id, title, author, genre, year_published, pages, is_read, rating, created_at, updated_at 
				 FROM books WHERE genre = ? ORDER BY title`
		args = []interface{}{genreFilter}
	} else {
		query = `SELECT id, title, author, genre, year_published, pages, is_read, rating, created_at, updated_at 
				 FROM books ORDER BY title`
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var book Book
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.Genre,
			&book.YearPublished,
			&book.Pages,
			&book.IsRead,
			&book.Rating,
			&book.CreatedAt,
			&book.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}

	return books, nil
}

func (r *BookRepository) SearchBooks(query string) ([]Book, error) {
	sqlQuery := `
	SELECT id, title, author, genre, year_published, pages, is_read, rating, created_at, updated_at 
	FROM books 
	WHERE title LIKE ? OR author LIKE ? 
	ORDER BY title
	`

	searchTerm := "%" + query + "%"
	rows, err := r.db.Query(sqlQuery, searchTerm, searchTerm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var book Book
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.Genre,
			&book.YearPublished,
			&book.Pages,
			&book.IsRead,
			&book.Rating,
			&book.CreatedAt,
			&book.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}

	return books, nil
}

func (r *BookRepository) UpdateBook(id int, title, author string) error {
	query := `UPDATE books SET title = ?, author = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`

	result, err := r.db.Exec(query, title, author, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *BookRepository) DeleteBook(id int) error {
	query := `DELETE FROM books WHERE id = ?`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *BookRepository) GetStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total books
	var totalBooks int
	err := r.db.QueryRow("SELECT COUNT(*) FROM books").Scan(&totalBooks)
	if err != nil {
		return nil, err
	}
	stats["total_books"] = totalBooks

	// Books by genre
	genreStats := make(map[string]int)
	rows, err := r.db.Query("SELECT genre, COUNT(*) FROM books GROUP BY genre")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var genre string
		var count int
		if err := rows.Scan(&genre, &count); err != nil {
			return nil, err
		}
		if genre == "" {
			genre = "Uncategorized"
		}
		genreStats[genre] = count
	}
	stats["books_by_genre"] = genreStats

	// Average rating
	var avgRating float64
	r.db.QueryRow("SELECT AVG(rating) FROM books WHERE rating > 0").Scan(&avgRating)
	stats["average_rating"] = avgRating

	// Read vs unread
	var readBooks int
	r.db.QueryRow("SELECT COUNT(*) FROM books WHERE is_read = 1").Scan(&readBooks)
	stats["read_books"] = readBooks
	stats["unread_books"] = totalBooks - readBooks

	return stats, nil
}
