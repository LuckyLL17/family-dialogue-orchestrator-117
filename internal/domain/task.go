package domain

import "time"

type Task = struct {
	ID          string
	FamilyID    string
	Kind        string
	ResourceID  string
	Status      string
	Attempts    int
	MaxAttempts int
	NextRunAt   time.Time
	Error       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Stats = struct {
	FamilyID           string
	TopicCount         int
	AnsweredTopicCount int
	ResponseCount      int
	Participation      map[string]int
	ThemeCounts        map[string]int
	MonthCounts        map[string]int
	GeneratedAt        time.Time
}
