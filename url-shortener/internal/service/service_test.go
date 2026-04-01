package service

import (
	"context"
	"testing"

	"url-shortener/internal/store"
)

func TestShortenSameURLReturnsSameShortLink(t *testing.T) {
	svc := New(store.NewMemoryStore(), "http://localhost:8080")

	first, err := svc.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatal(err)
	}

	if first.ShortURL != second.ShortURL {
		t.Fatalf("got %s and %s, want equal", first.ShortURL, second.ShortURL)
	}
}
