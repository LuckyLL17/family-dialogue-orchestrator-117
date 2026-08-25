package service

import (
	"context"
	"f/internal/domain"
	"f/internal/store"
	"f/pkg/ai"
	"f/pkg/clock"
	"f/pkg/id"
	"strings"
	"time"
)

type TopicService struct {
	db       *store.Store
	families *FamilyService
	catalog  *CatalogService
	client   ai.Client
	clock    clock.Clock
}

func NewTopicService(db *store.Store, f *FamilyService, catalog *CatalogService, client ai.Client) *TopicService {
	if catalog == nil {
		catalog = NewCatalogService()
	}
	if client == nil {
		client = ai.NewLocalClient()
	}
	return &TopicService{db: db, families: f, catalog: catalog, client: client}
}

func (s *TopicService) Today(familyID string,
	now time.Time,
) (domain.Topic, error) {
	date := s.clock.DateKey(now)
	if existing, ok := s.db.TopicByDate(familyID, date); ok {
		return existing, nil
	}
	return s.Generate(familyID, now)
}

func (s *TopicService) Generate(familyID string,
	now time.Time,
) (domain.Topic, error) {
	family, err := s.families.Get(familyID)
	if err != nil {
		return domain.Topic{}, err
	}
	members := s.families.Members(familyID)
	pref := s.families.Preference(familyID)
	recent := s.db.Topics(familyID)
	date := s.clock.DateKey(now)
	if existing, ok := s.db.TopicByDate(familyID, date); ok {
		return existing, nil
	}
	prompt := ai.BuildPrompt(family, members, s.families.Dynamics(familyID), pref, recent)
	candidate, err := s.client.Generate(context.Background(), prompt)
	if err != nil || !validCandidate(candidate) {
		candidate = s.catalogCandidate(family, members, pref, recent)
	}
	if s.forbidden(candidate.Title, pref.ForbiddenTopics) || s.recentTheme(candidate.Theme, recent, pref.CooldownDays, now) || candidate.Sensitivity > int(pref.MaxSensitivity) {
		candidate = s.catalogCandidate(family, members, pref, recent)
	}
	if s.forbidden(candidate.Title, pref.ForbiddenTopics) || candidate.Sensitivity > int(pref.MaxSensitivity) {
		candidate = s.fallback(pref, recent)
	}
	if s.recentTheme(candidate.Theme, recent, pref.CooldownDays, now) {
		candidate = s.fallback(pref, recent)
	}
	background := candidate.Background
	scores := s.catalog.Rank(family, members, pref, recent)
	if explanation := s.catalog.Explain(scores); explanation != "" {
		background += " 编排依据：" + explanation + "。"
	}
	t := domain.Topic{ID: id.New("top"), FamilyID: familyID, DateKey: date, Theme: candidate.Theme, Title: candidate.Title, Background: background, Prompt: candidate.Prompt, Directions: candidate.Directions, Sensitivity: domain.Sensitivity(candidate.Sensitivity), Source: "ai-context-orchestrator", Status: domain.TopicActive, CreatedAt: now.UTC(), ActivatedAt: now.UTC()}
	return t, s.db.SaveTopic(t)
}

func validCandidate(candidate ai.Candidate) bool {
	return strings.TrimSpace(candidate.Theme) != "" && strings.TrimSpace(candidate.Title) != "" && strings.TrimSpace(candidate.Prompt) != "" && candidate.Sensitivity >= 1 && candidate.Sensitivity <= 3
}

func (s *TopicService) catalogCandidate(family domain.Family, members []domain.Member, pref domain.Preference, recent []domain.Topic) ai.Candidate {
	scores := s.catalog.Rank(family, members, pref, recent)
	if len(scores) > 0 {
		if topic, err := s.catalog.Render(scores[0], family, s.families.Dynamics(family.ID)); err == nil {
			return ai.Candidate{Theme: topic.Theme, Title: topic.Title, Background: topic.Background, Prompt: topic.Prompt, Directions: topic.Directions, Sensitivity: int(topic.Sensitivity)}
		}
	}
	return s.fallback(pref, recent)
}

func (s *TopicService) forbidden(title string, words []string) bool {
	lower := strings.ToLower(title)
	for _, word := range words {
		if word != "" && strings.Contains(lower, strings.ToLower(word)) {
			return true
		}
	}
	return false
}

func (s *TopicService) recentTheme(theme string, recent []domain.Topic, days int, now time.Time) bool {
	if days <= 0 {
		return false
	}
	for _, topic := range recent {
		if topic.Theme == theme && now.Sub(topic.CreatedAt) < time.Duration(days)*24*time.Hour {
			return true
		}
	}
	return false
}

func (s *TopicService) fallback(pref domain.Preference, recent []domain.Topic) ai.Candidate {
	choices := []ai.Candidate{
		{Theme: "家庭小事", Title: "最近家里哪件小事让你觉得被照顾到了？", Background: "从具体的小事进入轻松的分享。", Prompt: "每个人只说一件，不需要解释得很完整。", Directions: []string{"说出事情经过", "说说当时的感受"}, Sensitivity: 1},
		{Theme: "童年记忆", Title: "你小时候最期待家里出现的一个味道是什么？", Background: "味道常常能把不同年龄的人带回自己的童年。", Prompt: "可以从一道菜或一次聚餐开始。", Directions: []string{"描述味道", "讲讲和谁一起吃过"}, Sensitivity: 1},
		{Theme: "家里的声音", Title: "哪个声音一出现，你就知道自己回到家了？", Background: "声音是低压力的共同记忆入口。", Prompt: "可以是人声、锅碗声、门声或一段音乐。", Directions: []string{"模仿或描述声音", "说说它通常在什么时候出现"}, Sensitivity: 1},
	}
	for _, choice := range choices {
		if choice.Sensitivity > int(pref.MaxSensitivity) {
			continue
		}
		used := false
		for _, topic := range recent {
			if topic.Theme == choice.Theme {
				used = true
				break
			}
		}
		if !used {
			return choice
		}
	}
	return choices[0]
}

func (s *TopicService) List(familyID string) []domain.Topic { return s.db.Topics(familyID) }
