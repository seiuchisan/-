package store

import (
	"context"
	"errors"
)

// Link — запись о короткой ссылке.
type Link struct {
	Code string
	URL  string
}

// Store описывает минимальный интерфейс хранилища.
type Store interface {
	Save(ctx context.Context, link Link) error
	GetByCode(ctx context.Context, code string) (Link, error)
	GetByURL(ctx context.Context, url string) (Link, error)
}

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)
