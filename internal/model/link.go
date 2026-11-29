package model

import "time"

type Link struct {
	ID          int64     `json:"id"`
	Code        string    `json:"code"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}

type Stats struct {
	Code      string `json:"code"`
	TotalHits int64  `json:"total_hits"`
}
