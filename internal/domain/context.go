package domain

import "time"

type Dynamic = struct {
	ID         string
	FamilyID   string
	Title      string
	Detail     string
	OccurredOn time.Time
	Active     bool
	CreatedAt  time.Time
}

type Preference = struct {
	FamilyID        string
	Tone            string
	MaxSensitivity  Sensitivity
	CooldownDays    int
	DailyEnabled    bool
	SafeTopics      []string
	ForbiddenTopics []string
	UpdatedAt       time.Time
}

type Session = struct {
	Token     string
	UserID    string
	FamilyID  string
	ExpiresAt time.Time
}
