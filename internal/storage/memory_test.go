package storage

import (
	"testing"
)

func TestMemoryStorage_SaveAndGet(t *testing.T) {
	s := NewMemoryStorage()
	err := s.Save("abcdefghij", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	orig, err := s.Get("abcdefghij")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if orig != "https://example.com" {
		t.Errorf("expected https://example.com, got %s", orig)
	}
}

func TestMemoryStorage_GetNotFound(t *testing.T) {
	s := NewMemoryStorage()
	_, err := s.Get("notexist00")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryStorage_GetByOriginal(t *testing.T) {
	s := NewMemoryStorage()
	s.Save("abcdefghij", "https://example.com")

	short, err := s.GetByOriginal("https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if short != "abcdefghij" {
		t.Errorf("expected abcdefghij, got %s", short)
	}
}

func TestMemoryStorage_GetByOriginalNotFound(t *testing.T) {
	s := NewMemoryStorage()
	_, err := s.GetByOriginal("https://notexist.com")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryStorage_UniqueMapping(t *testing.T) {
	s := NewMemoryStorage()
	s.Save("aaaaaaaaaa", "https://example.com")

	short, _ := s.GetByOriginal("https://example.com")
	if short != "aaaaaaaaaa" {
		t.Errorf("expected aaaaaaaaaa, got %s", short)
	}
}
