package storage

import "errors"

var ErrNotFound = errors.New("url not found")

type Storage interface {
	Save(shortURL, originalURL string) error
	Get(shortURL string) (string, error)
	GetByOriginal(originalURL string) (string, error)
}
