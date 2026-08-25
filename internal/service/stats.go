package service

import (
	"f/internal/domain"
	"f/internal/store"
	"time"
)

type StatsService struct {
	db       *store.Store
	families *FamilyService
}

func NewStatsService(db *store.Store, f *FamilyService) *StatsService {
	return &StatsService{db: db, families: f}
}
func (s *StatsService) Build(familyID string) domain.Stats {
	topics := s.db.Topics(familyID)
	members := s.families.Members(familyID)
	participation := map[string]int{}
	theme := map[string]int{}
	months := map[string]int{}
	answered := 0
	responses := 0
	for _, m := range members {
		participation[m.ID] = 0
	}
	for _, t := range topics {
		theme[t.Theme]++
		count := 0
		for _, r := range s.db.Responses(t.ID) {
			if r.Status != domain.ResponseConfirmed {
				continue
			}
			responses++
			count++
			participation[r.MemberID]++
			if r.CreatedAt.IsZero() {
				r.CreatedAt = r.ConfirmedAt
			}
			months[r.CreatedAt.Format("2006-01")]++
		}
		if count > 0 {
			answered++
		}
	}
	return domain.Stats{FamilyID: familyID, TopicCount: len(topics), AnsweredTopicCount: answered, ResponseCount: responses, Participation: participation, ThemeCounts: theme, MonthCounts: months, GeneratedAt: time.Now().UTC()}
}
