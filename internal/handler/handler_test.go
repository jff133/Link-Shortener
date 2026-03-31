package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"url-shortener/internal/storage"
)

func TestShorten_Success(t *testing.T) {
	store := storage.NewMemoryStorage()
	h := NewHandler(store)

	body := `{"url":"https://example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.Shorten(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", w.Code)
	}

	var resp ShortenResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if len(resp.ShortURL) != 10 {
		t.Errorf("expected short url length 10, got %d", len(resp.ShortURL))
	}
}

func TestShorten_EmptyURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	h := NewHandler(store)

	body := `{"url":""}`
	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.Shorten(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestShorten_DuplicateURL(t *testing.T) {
	store := storage.NewMemoryStorage()
	h := NewHandler(store)

	body := `{"url":"https://example.com"}`

	req1 := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
	w1 := httptest.NewRecorder()
	h.Shorten(w1, req1)

	req2 := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
	w2 := httptest.NewRecorder()
	h.Shorten(w2, req2)

	var resp1 ShortenResponse
	var resp2 ShortenResponse
	json.NewDecoder(w1.Body).Decode(&resp1)
	json.NewDecoder(w2.Body).Decode(&resp2)

	if resp1.ShortURL != resp2.ShortURL {
		t.Errorf("expected same short url for same original, got %s and %s", resp1.ShortURL, resp2.ShortURL)
	}
}

func TestShorten_InvalidMethod(t *testing.T) {
	store := storage.NewMemoryStorage()
	h := NewHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/shorten", nil)
	w := httptest.NewRecorder()
	h.Shorten(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", w.Code)
	}
}

func TestExpand_Success(t *testing.T) {
	store := storage.NewMemoryStorage()
	h := NewHandler(store)

	body := `{"url":"https://example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.Shorten(w, req)

	var shortenResp ShortenResponse
	json.NewDecoder(w.Body).Decode(&shortenResp)

	req2 := httptest.NewRequest(http.MethodGet, "/"+shortenResp.ShortURL, nil)
	w2 := httptest.NewRecorder()
	h.Expand(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w2.Code)
	}

	var expandResp ExpandResponse
	json.NewDecoder(w2.Body).Decode(&expandResp)
	if expandResp.OriginalURL != "https://example.com" {
		t.Errorf("expected https://example.com, got %s", expandResp.OriginalURL)
	}
}

func TestExpand_NotFound(t *testing.T) {
	store := storage.NewMemoryStorage()
	h := NewHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/nonexist00", nil)
	w := httptest.NewRecorder()
	h.Expand(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestShorten_InvalidBody(t *testing.T) {
	store := storage.NewMemoryStorage()
	h := NewHandler(store)

	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString("not json"))
	w := httptest.NewRecorder()
	h.Shorten(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}
