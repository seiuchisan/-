package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"url-shortener/internal/service"
	"url-shortener/internal/store"
)

// Handler обрабатывает HTTP-запросы.
type Handler struct {
	service *service.Service
}

type shortenRequest struct {
	URL string `json:"url"`
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

// Routes регистрирует маршруты сервиса.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{code}", h.Resolve)
	return mux
}

// Shorten читает URL из JSON, создаёт короткую ссылку и возвращает результат.
func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
		return
	}

	resp, err := h.service.Shorten(r.Context(), req.URL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// Resolve получает код из пути и возвращает оригинальный URL.
func (h *Handler) Resolve(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/")

	resp, err := h.service.Resolve(r.Context(), code)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		default:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// writeJSON — маленький helper для JSON-ответов.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
