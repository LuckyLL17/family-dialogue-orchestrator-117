package domain

import "time"

type AnnualBook = struct {
	ID           string
	FamilyID     string
	Year         int
	Status       string
	Title        string
	Introduction string
	Keywords     []string
	Markdown     string
	GeneratedAt  time.Time
	UpdatedAt    time.Time
}

type BookEntry = struct {
	ID         string
	BookID     string
	TopicID    string
	ResponseID string
	Month      int
	Quote      string
	Highlight  bool
	CreatedAt  time.Time
}
