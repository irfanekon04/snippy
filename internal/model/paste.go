package model

import (
	"time"
)

type Paste struct {
	ID            string
	Content       string
	Language      string
	ExpiresAt     *time.Time
	BurnAfterRead bool
	ViewCount     int
	CreatedAt     time.Time
}

type CreatePasteRequest struct {
	Content       string `json:"content"`
	Language      string `json:"language,omitempty"`
	TTLSeconds    int    `json:"ttl_seconds,omitempty"` // 0 = never expires
	BurnAfterRead bool   `json:"burn_after_read,omitempty"`
}

type PasteResponse struct {
	ID            string     `json:"id"`
	URL           string     `json:"url"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	BurnAfterRead bool       `json:"burn_after_read,omitempty"`
}
