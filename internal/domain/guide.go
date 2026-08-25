package domain

import "time"

type TopicGuide = struct {
	TopicID          string
	FamilyID         string
	Opening          string
	FollowUps        []string
	PassPhrase       string
	PauseAdvice      string
	ParticipantOrder []string
	CreatedAt        time.Time
}

type FamilyPulse = struct {
	FamilyID           string
	WindowDays         int
	TopicCount         int
	ConfirmedResponses int
	QuietMembers       []MemberCoverage
	ActiveThemes       []ThemePulse
	GentleSuggestion   string
	GeneratedAt        time.Time
}

type ThemePulse = struct {
	Theme       string
	Count       int
	LastSeen    time.Time
	Temperature string
}
