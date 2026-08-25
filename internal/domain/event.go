package domain

import "time"

type ConversationEvent = struct {
	ID           string
	FamilyID     string
	ActorID      string
	Kind         string
	ResourceType string
	ResourceID   string
	Payload      map[string]string
	OccurredAt   time.Time
}

type SafetyDecision = struct {
	Allowed     bool
	Level       string
	Reasons     []string
	Suggestions []string
	CheckedAt   time.Time
}

type MemberCoverage = struct {
	MemberID        string
	MemberName      string
	AnswerCount     int
	LastAnswerAt    time.Time
	NeedsInvitation bool
}
