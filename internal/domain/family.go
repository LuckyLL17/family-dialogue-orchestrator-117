package domain

import "time"

type Family = struct {
	ID        string
	Name      string
	Motto     string
	CreatedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Member = struct {
	ID         string
	FamilyID   string
	Name       string
	CallName   string
	Age        int
	Occupation string
	Traits     []string
	Role       string
	Generation int
	Active     bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Relationship = struct {
	ID           string
	FamilyID     string
	FromMemberID string
	ToMemberID   string
	Kind         string
	CreatedAt    time.Time
}
