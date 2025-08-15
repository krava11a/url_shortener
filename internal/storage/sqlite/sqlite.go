package sqlite

import (
	"database/sql"
	"fmt"
	"url_shortener/internal/storage"

	"github.com/mattn/go-sqlite3"
	_ "github.com/mattn/go-sqlite3" // Import the SQLite driver
)

type Storage struct {
	db *sql.DB
}

func NewStorage(storagePath string) (*Storage, error) {
	const op = "storage.sqlite.New"

	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to open database: %w", op, err)
	}

	stmt, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS urls (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		short_url TEXT NOT NULL UNIQUE,
		long_url TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS idx_short_url ON urls(short_url);
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to prepare table creation statement: %w", op, err)
	}

	defer stmt.Close()
	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to exec prepare statement: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) SaveURL(shortURL, longURL string) error {
	const op = "storage.sqlite.SaveURL"

	stmt, err := s.db.Prepare("INSERT INTO urls (short_url, long_url) VALUES (?, ?)")
	if err != nil {
		return fmt.Errorf("%s: failed to prepare insert statement: %w", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(shortURL, longURL)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.Code == sqlite3.ErrConstraint {
			return fmt.Errorf("%s: failed to execute insert statement: %w", op, storage.ErrURLExists)
		}
	}

	return nil
}

func (s *Storage) GetURL(shortURL string) (string, error) {
	const op = "storage.sqlite.GetURL"

	stmt, err := s.db.Prepare("SELECT long_url FROM urls WHERE short_url = ?")
	if err != nil {
		return "", fmt.Errorf("%s: failed to prepare select statement: %w", op, err)
	}
	defer stmt.Close()

	var longURL string
	err = stmt.QueryRow(shortURL).Scan(&longURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("%s: %w", op, storage.ErrURLNotFound)
		}
		return "", fmt.Errorf("%s: failed to execute select statement: %w", op, err)
	}

	return longURL, nil
}

func (s *Storage) DeleteURL(shortURL string) error {
	const op = "storage.sqlite.DeleteURL"

	stmt, err := s.db.Prepare("DELETE FROM urls WHERE short_url = ?")
	if err != nil {
		return fmt.Errorf("%s: failed to prepare DELETE statement: %w", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(shortURL)
	if err != nil {
		return fmt.Errorf("%s: failed to execute DELETE statement: %w", op, err)
	}

	return nil
}
