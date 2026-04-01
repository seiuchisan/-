package service

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"url-shortener/internal/store"
	"url-shortener/pkg/code"
)

// Service содержит бизнес-логику приложения.
type Service struct {
	store   store.Store
	baseURL string
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

type ResolveResponse struct {
	URL string `json:"url"`
}

func New(st store.Store, baseURL string) *Service {
	return &Service{store: st, baseURL: strings.TrimRight(baseURL, "/")}
}

// Shorten создаёт короткую ссылку или возвращает уже существующую для того же URL.
func (s *Service) Shorten(ctx context.Context, rawURL string) (ShortenResponse, error) {
	if _, err := url.ParseRequestURI(rawURL); err != nil {
		return ShortenResponse{}, errors.New("invalid url")
	}

	// Если URL уже сохранялся раньше, возвращаем старую короткую ссылку.
	existing, err := s.store.GetByURL(ctx, rawURL)
	if err == nil {
		return ShortenResponse{ShortURL: s.baseURL + "/" + existing.Code}, nil
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return ShortenResponse{}, err
	}

	// Генерируем код до тех пор, пока не получим уникальный.
	for {
		generated, err := code.Generate()
		if err != nil {
			return ShortenResponse{}, err
		}

		link := store.Link{Code: generated, URL: rawURL}
		err = s.store.Save(ctx, link)
		if err == nil {
			return ShortenResponse{ShortURL: s.baseURL + "/" + generated}, nil
		}
		if errors.Is(err, store.ErrConflict) {
			continue
		}
		return ShortenResponse{}, err
	}
}

// Resolve ищет оригинальный URL по короткому коду.
func (s *Service) Resolve(ctx context.Context, shortCode string) (ResolveResponse, error) {
	if !code.Valid(shortCode) {
		return ResolveResponse{}, errors.New("invalid code")
	}

	link, err := s.store.GetByCode(ctx, shortCode)
	if err != nil {
		return ResolveResponse{}, err
	}
	return ResolveResponse{URL: link.URL}, nil
}
