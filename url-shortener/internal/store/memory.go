package store

import (
	"context"
	"sync"
)

// MemoryStore хранит ссылки в памяти приложения.
type MemoryStore struct {
	mu     sync.RWMutex
	byCode map[string]Link
	byURL  map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byCode: make(map[string]Link),
		byURL:  make(map[string]string),
	}
}

// Save сохраняет новую ссылку, если код и URL ещё не существуют.
func (s *MemoryStore) Save(_ context.Context, link Link) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.byCode[link.Code]; ok {
		return ErrConflict
	}
	if _, ok := s.byURL[link.URL]; ok {
		return ErrConflict
	}

	s.byCode[link.Code] = link
	s.byURL[link.URL] = link.Code
	return nil
}

// GetByCode ищет ссылку по короткому коду.
func (s *MemoryStore) GetByCode(_ context.Context, code string) (Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.byCode[code]
	if !ok {
		return Link{}, ErrNotFound
	}
	return link, nil
}

// GetByURL ищет ссылку по оригинальному URL.
func (s *MemoryStore) GetByURL(_ context.Context, url string) (Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	code, ok := s.byURL[url]
	if !ok {
		return Link{}, ErrNotFound
	}
	return s.byCode[code], nil
}
