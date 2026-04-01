package store

import (
	"context"
	"testing"
)

func TestMemoryStore(t *testing.T) {
	s := NewMemoryStore()
	link := Link{Code: "Ab3xY_12Qw", URL: "https://example.com"}

	if err := s.Save(context.Background(), link); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetByCode(context.Background(), link.Code)
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != link.URL {
		t.Fatalf("got %s want %s", got.URL, link.URL)
	}
}
