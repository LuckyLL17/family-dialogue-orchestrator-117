package service

import (
	"f/internal/domain"
	"f/internal/store"
	"time"
)

type ReviewService struct {
	db       *store.Store
	families *FamilyService
}

func NewReviewService(db *store.Store, f *FamilyService) *ReviewService {
	return &ReviewService{db: db, families: f}
}
func (s *ReviewService) Eligible(familyID string, now time.Time) []domain.TopicReview {
	topics := s.db.Topics(familyID)
	out := []domain.TopicReview{}
	for _, t := range topics {
		responses := s.db.Responses(t.ID)
		last := t.CreatedAt
		for _, r := range responses {
			if r.ConfirmedAt.After(last) {
				last = r.ConfirmedAt
			}
		}
		age := now.Sub(last)
		pref := s.families.Preference(familyID)
		eligible := age >= time.Duration(pref.CooldownDays)*24*time.Hour
		reason := "冷却期未结束"
		if eligible {
			reason = "可以重新讨论"
		}
		out = append(out, domain.TopicReview{Topic: t, AnswerCount: len(responses), LastDiscussed: last, Eligible: eligible, Reason: reason})
	}
	return out
}
func (s *ReviewService) Reopen(familyID,
	topicID string,
	now time.Time,
) (domain.Topic, error) {
	old, ok := s.db.Topic(topicID)
	if !ok || old.FamilyID != familyID {
		return domain.Topic{}, domain.ErrNotFound
	}
	review := s.Eligible(familyID, now)
	allowed := false
	for _, item := range review {
		if item.Topic.ID == topicID {
			allowed = item.Eligible
		}
	}
	if !allowed {
		return domain.Topic{}, domain.ErrCooldown
	}
	newTopic := old
	newTopic.ID = ""
	newTopic.DateKey = now.UTC().Format("2006-01-02")
	newTopic.ReopenOf = old.ID
	newTopic.CreatedAt = now.UTC()
	newTopic.ActivatedAt = now.UTC()
	newTopic.Status = domain.TopicActive
	newTopic.Title = "重新聊聊：" + old.Title
	newTopic.ID = topicID + "-reopen-" + now.UTC().Format("20060102150405")
	return newTopic, s.db.SaveTopic(newTopic)
}
