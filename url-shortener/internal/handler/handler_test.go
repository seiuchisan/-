package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"url-shortener/internal/service"
	"url-shortener/internal/store"
)

func TestShorten(t *testing.T) {
	h := New(service.New(store.NewMemoryStore(), "http://localhost:8080"))

	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(`{"url":"https://example.com"}`))
	w := httptest.NewRecorder()

	h.Routes().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("got %d want %d", w.Code, http.StatusOK)
	}
}
