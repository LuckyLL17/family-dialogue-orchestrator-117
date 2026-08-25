package domain

import "time"

type ConversationInsight = struct {
	ID         string
	FamilyID   string
	Kind       string
	Title      string
	Summary    string
	Evidence   []InsightEvidence
	Confidence float64
	Action     string
	Status     string
	CreatedAt  time.Time
}

type InsightEvidence = struct {
	SourceType string
	SourceID   string
	Label      string
	Weight     int
}

type ConversationPlan = struct {
	FamilyID    string
	WindowStart time.Time
	WindowEnd   time.Time
	Steps       []PlanStep
	Guardrails  []string
	GeneratedAt time.Time
}

type PlanStep = struct {
	DayOffset    int
	Theme        string
	Prompt       string
	Participants []string
	Reason       string
	Sensitivity  Sensitivity
}
