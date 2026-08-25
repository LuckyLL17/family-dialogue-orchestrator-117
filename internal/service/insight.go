package service

import (
	"sort"
	"strconv"
	"time"

	"f/internal/domain"
	"f/internal/store"
	"f/pkg/id"
)

type InsightService struct {
	db       *store.Store
	families *FamilyService
	pulse    *PulseService
	safety   *SafetyService
}

func NewInsightService(db *store.Store, families *FamilyService, pulse *PulseService, safety *SafetyService) *InsightService {
	return &InsightService{db: db, families: families, pulse: pulse, safety: safety}
}

func (s *InsightService) Build(familyID string) ([]domain.ConversationInsight, error) {
	if _, err := s.families.Get(familyID); err != nil {
		return nil, err
	}
	stored := s.db.Insights(familyID)
	if len(stored) > 0 {
		sort.Slice(stored, func(i, j int) bool { return stored[i].CreatedAt.After(stored[j].CreatedAt) })
		return stored, nil
	}
	item, err := s.Generate(familyID, "first_view")
	if err != nil {
		return nil, err
	}
	return []domain.ConversationInsight{item}, nil
}

func (s *InsightService) Generate(familyID,
	reason string,
) (domain.ConversationInsight, error) {
	family, err := s.families.Get(familyID)
	if err != nil {
		return domain.ConversationInsight{}, err
	}
	pulse := s.pulse.Build(familyID, 30)
	members := s.families.Members(familyID)
	topics := s.db.Topics(familyID)
	evidence := []domain.InsightEvidence{{SourceType: "pulse", SourceID: familyID, Label: "近30天家庭脉搏", Weight: pulse.ConfirmedResponses}}
	for _, theme := range pulse.ActiveThemes {
		evidence = append(evidence, domain.InsightEvidence{SourceType: "theme", SourceID: theme.Theme, Label: theme.Theme + "出现" + itoa(theme.Count) + "次", Weight: theme.Count})
	}
	kind, title, summary, action := "rhythm", "你们家的对话节奏", "目前还在建立家庭对话样本。可以继续从具体的小事开始，不急着追问结论。", "下一题优先使用一个人可以用一句话回答的轻松入口。"
	if len(topics) > 0 && pulse.ConfirmedResponses > 0 {
		kind = "participation"
		title = family.Name + "已经有了自己的说话节奏"
		summary = "有成员已经愿意把具体经历保存下来，下一步可以邀请还没有回答的人先补充一个不同视角。"
		action = pulse.GentleSuggestion
	}
	if len(pulse.ActiveThemes) > 0 && pulse.ActiveThemes[0].Temperature == "活跃" {
		kind = "theme_balance"
		title = "最近的主题有点集中"
		summary = "“" + pulse.ActiveThemes[0].Theme + "”最近出现得较多，换一个地点、物件或声音作为入口，可能会带来新的故事。"
		action = "下一道题避开重复主题，改从感官或空间开始。"
	}
	decision := s.safety.Check(title, summary, s.families.Preference(familyID), members)
	if !decision.Allowed {
		action = "先调整家庭禁忌设置，再生成这条洞察。"
	}
	item := domain.ConversationInsight{ID: id.New("ins"), FamilyID: familyID, Kind: kind, Title: title, Summary: summary, Evidence: evidence, Confidence: confidence(pulse), Action: action, Status: "ready", CreatedAt: time.Now().UTC()}
	if reason != "" {
		item.Summary += "（触发原因：" + reason + "）"
	}
	return item, s.db.SaveInsight(item)
}
func confidence(p domain.FamilyPulse) float64 {
	if p.TopicCount == 0 {
		return .25
	}
	value := float64(p.ConfirmedResponses) / float64(p.TopicCount*2)
	if value > .95 {
		value = .95
	}
	return value
}
func itoa(v int) string { return strconv.Itoa(v) }
