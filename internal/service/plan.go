package service

import (
	"fmt"
	"sort"
	"time"

	"f/internal/domain"
	"f/internal/store"
)

type PlanService struct {
	db       *store.Store
	families *FamilyService
	safety   *SafetyService
}

func NewPlanService(db *store.Store, families *FamilyService, safety *SafetyService) *PlanService {
	return &PlanService{db: db, families: families, safety: safety}
}

func (s *PlanService) Build(familyID string,
	start time.Time,
	days int,
) (domain.ConversationPlan, error) {
	if days < 3 || days > 14 {
		return domain.ConversationPlan{}, domain.ErrInvalid
	}
	if existing, ok := s.db.Plan(familyID); ok && existing.WindowStart.Format("2006-01-02") == start.UTC().Format("2006-01-02") && existing.WindowEnd.Sub(existing.WindowStart) >= time.Duration(days-1)*24*time.Hour {
		return existing, nil
	}
	members := s.families.Members(familyID)
	if len(members) == 0 {
		return domain.ConversationPlan{}, domain.ErrInvalid
	}
	pref := s.families.Preference(familyID)
	themes := []string{"最近的小事", "童年味道", "第一次远行", "家里的声音", "未完成的愿望", "共同的地方", "给未来的一句话"}
	steps := make([]domain.PlanStep, 0, days)
	for offset := 0; offset < days; offset++ {
		theme := themes[offset%len(themes)]
		sensitivity := domain.SensitivityLight
		if offset%3 == 1 {
			sensitivity = domain.SensitivityWarm
		}
		if sensitivity > pref.MaxSensitivity {
			sensitivity = pref.MaxSensitivity
		}
		prompt := fmt.Sprintf("在第%d天，聊聊%s：每个人分享一个具体片段。", offset+1, theme)
		participants := participantRotation(members, offset)
		steps = append(steps, domain.PlanStep{DayOffset: offset, Theme: theme, Prompt: prompt, Participants: participants, Reason: "错开记忆、日常和愿望，给家庭留下不同入口", Sensitivity: sensitivity})
	}
	plan := domain.ConversationPlan{FamilyID: familyID, WindowStart: start.UTC(), WindowEnd: start.UTC().Add(time.Duration(days-1) * 24 * time.Hour), Steps: steps, Guardrails: []string{"遵守家庭禁忌主题", "同一主题进入冷却窗口后再重开", "任何成员都可以使用跳过口令", "语音回答必须先完成格式校验"}, GeneratedAt: time.Now().UTC()}
	return plan, s.db.SavePlan(plan)
}
func participantRotation(members []domain.Member, offset int) []string {
	sorted := append([]domain.Member{}, members...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Generation < sorted[j].Generation })
	out := []string{}
	for i := 0; i < len(sorted); i++ {
		out = append(out, sorted[(i+offset)%len(sorted)].ID)
	}
	return out
}
func (s *PlanService) Get(familyID string) (domain.ConversationPlan, error) {
	p, ok := s.db.Plan(familyID)
	if !ok {
		return p, domain.ErrNotFound
	}
	return p, nil
}
