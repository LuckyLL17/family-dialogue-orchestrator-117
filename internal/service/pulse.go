package service

import (
	"sort"
	"time"

	"f/internal/domain"
	"f/internal/store"
)

type PulseService struct {
	db       *store.Store
	families *FamilyService
}

func NewPulseService(db *store.Store, families *FamilyService) *PulseService {
	return &PulseService{db: db, families: families}
}

func (s *PulseService) Build(familyID string, days int) domain.FamilyPulse {
	if days < 1 {
		days = 30
	}
	now := time.Now().UTC()
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	topics := s.db.Topics(familyID)
	members := s.families.Members(familyID)
	answers := map[string][]domain.Response{}
	for _, topic := range topics {
		for _, response := range s.db.Responses(topic.ID) {
			if response.Status == domain.ResponseConfirmed && response.ConfirmedAt.After(cutoff) {
				answers[response.MemberID] = append(answers[response.MemberID], response)
			}
		}
	}
	quiet := []domain.MemberCoverage{}
	for _, member := range members {
		rows := answers[member.ID]
		last := time.Time{}
		for _, row := range rows {
			if row.ConfirmedAt.After(last) {
				last = row.ConfirmedAt
			}
		}
		if len(rows) == 0 {
			quiet = append(quiet, domain.MemberCoverage{MemberID: member.ID, MemberName: member.CallName, NeedsInvitation: false})
		} else {
			quiet = append(quiet, domain.MemberCoverage{MemberID: member.ID, MemberName: member.CallName, AnswerCount: len(rows), LastAnswerAt: last, NeedsInvitation: len(rows) == 1})
		}
	}
	themes := map[string]*domain.ThemePulse{}
	for _, topic := range topics {
		if topic.CreatedAt.Before(cutoff) {
			continue
		}
		item := themes[topic.Theme]
		if item == nil {
			item = &domain.ThemePulse{Theme: topic.Theme, LastSeen: topic.CreatedAt, Temperature: "温和"}
			themes[topic.Theme] = item
		}
		item.Count++
		if topic.CreatedAt.After(item.LastSeen) {
			item.LastSeen = topic.CreatedAt
		}
	}
	active := make([]domain.ThemePulse, 0, len(themes))
	for _, item := range themes {
		if item.Count >= 3 {
			item.Temperature = "活跃"
		}
		active = append(active, *item)
	}
	sort.Slice(active, func(i, j int) bool { return active[i].Count > active[j].Count })
	return domain.FamilyPulse{FamilyID: familyID, WindowDays: days, TopicCount: len(topics), ConfirmedResponses: countAnswers(answers), QuietMembers: quiet, ActiveThemes: active, GentleSuggestion: s.suggestion(quiet, active), GeneratedAt: now}
}

func countAnswers(value map[string][]domain.Response) int {
	total := 0
	for _, rows := range value {
		total += len(rows)
	}
	return total
}
func (s *PulseService) suggestion(quiet []domain.MemberCoverage, themes []domain.ThemePulse) string {
	if len(quiet) > 0 && quiet[0].NeedsInvitation {
		return quiet[0].MemberName + "最近参与较少，可以把下一道问题设计成更容易用一句话回答的形式。"
	}
	if len(themes) > 0 && themes[0].Temperature == "活跃" {
		return "最近反复聊到了" + themes[0].Theme + "，下一次可以换到一个具体物件或地点，避免重复问同一角度。"
	}
	return "目前的节奏很自然，可以继续保持每次只围绕一个具体画面展开。"
}
