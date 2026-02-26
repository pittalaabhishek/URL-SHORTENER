package store

import (
	"time"
)

type URLMapping struct {
	ShortURL    string    `json:"short_url"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}

type URLStore interface {
	Save(shortURL string, originalURL string) error
	
	Get(shortURL string) (string, error)
}