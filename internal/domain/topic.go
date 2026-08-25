package domain

import "time"

type Topic = struct {
	ID          string
	FamilyID    string
	DateKey     string
	Theme       string
	Title       string
	Background  string
	Prompt      string
	Directions  []string
	Sensitivity Sensitivity
	Source      string
	Status      string
	ReopenOf    string
	CreatedAt   time.Time
	ActivatedAt time.Time
}

type TopicReview = struct {
	Topic         Topic
	AnswerCount   int
	LastDiscussed time.Time
	Eligible      bool
	Reason        string
}
