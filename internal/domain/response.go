package domain

import "time"

type Response = struct {
	ID          string
	TopicID     string
	FamilyID    string
	MemberID    string
	Text        string
	Status      string
	AudioID     string
	Transcript  string
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ConfirmedAt time.Time
}

type AudioAsset = struct {
	ID               string
	ResponseID       string
	FamilyID         string
	FileName         string
	ContentType      string
	Size             int64
	DurationSeconds  int
	Path             string
	TranscriptStatus string
	CreatedAt        time.Time
}
