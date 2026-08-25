package domain

import "time"

type ReadinessReport = struct {
	FamilyID         string
	Score            int
	Stage            string
	Dimensions       []ReadinessDimension
	MissingPieces    []string
	RecommendedSteps []ReadinessStep
	GeneratedAt      time.Time
}

type ReadinessDimension = struct {
	Name        string
	Score       int
	Weight      int
	Explanation string
	Evidence    []string
}

type ReadinessStep = struct {
	Priority string
	Title    string
	Reason   string
	Action   string
}

type ParticipationMatrix = struct {
	FamilyID       string
	Members        []ParticipationMember
	Topics         []ParticipationTopic
	Cells          []ParticipationCell
	Coverage       float64
	InvitationPlan []InvitationSuggestion
	GeneratedAt    time.Time
}

type ParticipationMember = struct {
	MemberID     string
	Name         string
	AnswerCount  int
	TopicCount   int
	LastAnswered time.Time
	Coverage     float64
	Voice        string
}

type ParticipationTopic = struct {
	TopicID       string
	DateKey       string
	Theme         string
	Title         string
	AnsweredCount int
	MemberCount   int
	Completion    float64
}

type ParticipationCell = struct {
	MemberID  string
	TopicID   string
	Status    string
	Version   int
	UpdatedAt time.Time
}

type InvitationSuggestion = struct {
	MemberID string
	Member   string
	TopicID  string
	Message  string
	Reason   string
	Priority int
}

type BookCuration = struct {
	FamilyID      string
	Year          int
	Months        []MonthCuration
	MemberQuotes  []MemberQuoteSet
	ThemeArc      []ThemeArcPoint
	EditorialNote string
	GeneratedAt   time.Time
}

type MonthCuration = struct {
	Month      int
	Label      string
	TopicCount int
	QuoteCount int
	Highlights []CurationQuote
	Mood       string
}

type CurationQuote = struct {
	TopicID    string
	ResponseID string
	MemberName string
	Theme      string
	Quote      string
	Reason     string
}

type MemberQuoteSet = struct {
	MemberID   string
	MemberName string
	Count      int
	Quotes     []CurationQuote
	Signature  string
}

type ThemeArcPoint = struct {
	Theme       string
	FirstSeen   time.Time
	LastSeen    time.Time
	Count       int
	Direction   string
	Description string
}

type ConversationRhythm = struct {
	FamilyID       string
	WindowDays     int
	Daily          []RhythmDay
	BestDays       []string
	QuietDays      []string
	Consistency    float64
	Recommendation string
	GeneratedAt    time.Time
}

type RhythmDay = struct {
	DateKey    string
	TopicCount int
	Answers    int
	Members    int
	Intensity  float64
	Label      string
}
