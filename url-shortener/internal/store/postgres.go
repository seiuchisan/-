package store

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

// PostgresStore хранит ссылки в PostgreSQL.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore подключается к БД и создаёт таблицу при старте.
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	query := `
    CREATE TABLE IF NOT EXISTS links (
        code VARCHAR(10) PRIMARY KEY,
        url TEXT NOT NULL UNIQUE
    )`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return nil, err
	}

	return &PostgresStore{db: db}, nil
}

// Save сохраняет новую ссылку в таблицу.
func (s *PostgresStore) Save(ctx context.Context, link Link) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO links(code, url) VALUES($1, $2)`, link.Code, link.URL)
	if err != nil {
		return ErrConflict
	}
	return nil
}

// GetByCode возвращает ссылку по короткому коду.
func (s *PostgresStore) GetByCode(ctx context.Context, code string) (Link, error) {
	var link Link
	err := s.db.QueryRowContext(ctx, `SELECT code, url FROM links WHERE code = $1`, code).Scan(&link.Code, &link.URL)
	if err == sql.ErrNoRows {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, err
	}
	return link, nil
}

// GetByURL возвращает уже существующую запись по оригинальному URL.
func (s *PostgresStore) GetByURL(ctx context.Context, url string) (Link, error) {
	var link Link
	err := s.db.QueryRowContext(ctx, `SELECT code, url FROM links WHERE url = $1`, url).Scan(&link.Code, &link.URL)
	if err == sql.ErrNoRows {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, err
	}
	return link, nil
}
