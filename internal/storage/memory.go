package storage

import "sync"

type MemoryStorage struct {
	mu            sync.RWMutex
	shortToOrig   map[string]string
	origToShort   map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		shortToOrig: make(map[string]string),
		origToShort: make(map[string]string),
	}
}

func (s *MemoryStorage) Save(shortURL, originalURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.shortToOrig[shortURL] = originalURL
	s.origToShort[originalURL] = shortURL
	return nil
}

func (s *MemoryStorage) Get(shortURL string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orig, ok := s.shortToOrig[shortURL]
	if !ok {
		return "", ErrNotFound
	}
	return orig, nil
}

func (s *MemoryStorage) GetByOriginal(originalURL string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	short, ok := s.origToShort[originalURL]
	if !ok {
		return "", ErrNotFound
	}
	return short, nil
}
