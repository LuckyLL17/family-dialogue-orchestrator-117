package domain

import "time"

type TopicTemplate = struct {
	ID            string
	Theme         string
	TitlePattern  string
	PromptPattern string
	RequiredRoles []string
	Tags          []string
	Sensitivity   Sensitivity
	Season        string
	Active        bool
}

type TopicScore = struct {
	TemplateID       string
	Theme            string
	Novelty          float64
	RelationshipFit  float64
	SafetyFit        float64
	ParticipationFit float64
	Total            float64
	Reasons          []string
	ScoredAt         time.Time
}

type ResponseComparison = struct {
	Theme         string
	TopicCount    int
	ResponseCount int
	Years         []int
	Snapshots     []ComparisonSnapshot
	Contrast      string
	GeneratedAt   time.Time
}

type ComparisonSnapshot = struct {
	Year             int
	TopicTitle       string
	MemberName       string
	Quote            string
	SourceTopicID    string
	SourceResponseID string
}
