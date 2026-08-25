package service

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"f/internal/domain"
)

type CatalogService struct{}

func NewCatalogService() *CatalogService { return &CatalogService{} }
func (s *CatalogService) Templates() []domain.TopicTemplate {
	return []domain.TopicTemplate{
		{ID: "tpl-memory-food", Theme: "童年味道", TitlePattern: "你小时候最期待家里出现的一个味道是什么？", PromptPattern: "从一道菜或一次聚餐开始，不需要讲完整故事。", Tags: []string{"童年", "食物", "轻松"}, Sensitivity: 1, Active: true},
		{ID: "tpl-first-trip", Theme: "第一次远行", TitlePattern: "家里第一次一起远行时，谁最紧张，谁最兴奋？", PromptPattern: "每个人只说一个记得最清楚的画面。", Tags: []string{"旅行", "共同经历"}, Sensitivity: 1, Active: true},
		{ID: "tpl-unspoken-wish", Theme: "代际愿望", TitlePattern: "如果今年只能实现一个家庭小愿望，你希望是什么？", PromptPattern: "可以先说一个不需要花很多钱的愿望。", Tags: []string{"愿望", "未来"}, Sensitivity: 2, Active: true},
		{ID: "tpl-home-sound", Theme: "家里的声音", TitlePattern: "哪个声音一出现，你就知道自己回到家了？", PromptPattern: "可以是人声、锅碗声、门声或一段音乐。", Tags: []string{"声音", "空间"}, Sensitivity: 1, Active: true},
		{ID: "tpl-life-choice", Theme: "人生选择", TitlePattern: "如果回到一个人生岔路口，你会给当时的自己什么提醒？", PromptPattern: "可以跳过不想展开的经历，只说一个现在仍然相信的原则。", Tags: []string{"选择", "成长"}, Sensitivity: 3, Active: true},
		{ID: "tpl-new-chapter", Theme: "家庭新章", TitlePattern: "关于最近家里发生的变化，你最期待接下来出现什么？", PromptPattern: "从一个具体的新计划或新习惯说起。", Tags: []string{"动态", "未来"}, Sensitivity: 2, Active: true},
		{ID: "tpl-object-story", Theme: "物件记忆", TitlePattern: "家里哪一件不起眼的东西，背后其实有一段故事？", PromptPattern: "把物件放到桌上，先描述它的样子和来历。", Tags: []string{"物件", "故事"}, Sensitivity: 1, Active: true},
	}
}
func (s *CatalogService) Rank(family domain.Family, members []domain.Member, preference domain.Preference, recent []domain.Topic) []domain.TopicScore {
	used := map[string]int{}
	for _, t := range recent {
		used[t.Theme]++
	}
	roles := map[string]bool{}
	for _, m := range members {
		roles[m.Role] = true
	}
	scores := []domain.TopicScore{}
	now := time.Now().UTC()
	for _, tpl := range s.Templates() {
		if !tpl.Active || tpl.Sensitivity > preference.MaxSensitivity {
			continue
		}
		score := domain.TopicScore{TemplateID: tpl.ID, Theme: tpl.Theme, SafetyFit: 1, ScoredAt: now}
		score.Novelty = 1 / (1 + float64(used[tpl.Theme]))
		if used[tpl.Theme] == 0 {
			score.Reasons = append(score.Reasons, "近期没有出现过该主题")
		}
		score.RelationshipFit = .55
		if len(members) >= 2 {
			score.RelationshipFit += .25
		}
		for _, role := range tpl.RequiredRoles {
			if roles[role] {
				score.RelationshipFit += .15
				score.Reasons = append(score.Reasons, "匹配家庭角色："+role)
			}
		}
		score.ParticipationFit = .5
		if len(members) > 0 {
			score.ParticipationFit += .1
		}
		score.Total = score.Novelty*.35 + score.RelationshipFit*.3 + score.SafetyFit*.2 + score.ParticipationFit*.15
		scores = append(scores, score)
	}
	sort.Slice(scores, func(i, j int) bool { return scores[i].Total > scores[j].Total })
	return scores
}
func (s *CatalogService) Render(score domain.TopicScore,
	family domain.Family,
	dynamics []domain.Dynamic,
) (domain.Topic, error) {
	for _, tpl := range s.Templates() {
		if tpl.ID != score.TemplateID {
			continue
		}
		background := fmt.Sprintf("这道题结合了%s的家庭成员结构。", family.Name)
		if len(dynamics) > 0 {
			background += " 最近动态：" + dynamics[0].Title + "。"
		}
		return domain.Topic{Theme: tpl.Theme, Title: tpl.TitlePattern, Background: background, Prompt: tpl.PromptPattern, Directions: []string{"先说一个具体时间、地点或物件", "分享当时没有说出口的感受", "邀请另一位成员补充不同版本"}, Sensitivity: tpl.Sensitivity, Source: "curated-context-catalog", Status: domain.TopicActive}, nil
	}
	return domain.Topic{}, domain.ErrNotFound
}
func (s *CatalogService) Explain(scores []domain.TopicScore) string {
	if len(scores) == 0 {
		return "没有符合边界的模板"
	}
	parts := []string{}
	for _, score := range scores[:min(3, len(scores))] {
		parts = append(parts, fmt.Sprintf("%s %.2f（%s）", score.Theme, score.Total, strings.Join(score.Reasons, "、")))
	}
	return strings.Join(parts, "；")
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
