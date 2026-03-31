package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"url-shortener/internal/shortener"
	"url-shortener/internal/storage"
)

type Handler struct {
	store storage.Storage
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
}

type ExpandResponse struct {
	OriginalURL string `json:"original_url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func NewHandler(store storage.Storage) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request body"})
		return
	}

	if req.URL == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "url is required"})
		return
	}

	existing, err := h.store.GetByOriginal(req.URL)
	if err == nil {
		writeJSON(w, http.StatusOK, ShortenResponse{ShortURL: existing})
		return
	}

	short := shortener.Generate(req.URL)

	for salt := 1; ; salt++ {
		_, err := h.store.Get(short)
		if errors.Is(err, storage.ErrNotFound) {
			break
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "storage error"})
			return
		}
		short = shortener.GenerateWithSalt(req.URL, salt)
	}

	if err := h.store.Save(short, req.URL); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "failed to save url"})
		return
	}

	writeJSON(w, http.StatusCreated, ShortenResponse{ShortURL: short})
}

func (h *Handler) Expand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	shortURL := r.URL.Path[1:]
	if shortURL == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "short url is required"})
		return
	}

	originalURL, err := h.store.Get(shortURL)
	if errors.Is(err, storage.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "url not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "storage error"})
		return
	}

	writeJSON(w, http.StatusOK, ExpandResponse{OriginalURL: originalURL})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
