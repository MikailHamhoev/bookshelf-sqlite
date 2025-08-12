# BookShelf

CLI book manager using SQLite.

## Skills
SQLite, `database/sql`, CRUD, prepared statements, data modeling

## Quick Start
```bash
go run main.go
# or
go build -o bookshelf
```

## Features
- Add, list, search, update, delete books  
- Filter by genre  
- Library stats (total, read/unread, genre breakdown)  
- Persistent storage (`bookshelf.db`)

## Commands
```bash
bookshelf add "Title" "Author" "Genre"
bookshelf list [--genre=Genre]
bookshelf search "query"
bookshelf update ID "New Title" "New Author"
bookshelf delete ID
bookshelf stats
```

## Dependencies
- `github.com/mattn/go-sqlite3`  
Run `go mod tidy` to install.

## Database
- Auto-creates `bookshelf.db` with indexed table  
- Fields: title, author, genre, year, pages, read status, rating


MIT License