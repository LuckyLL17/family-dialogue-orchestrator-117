package ai

import (
	"f/internal/domain"
	"fmt"
	"strings"
)

func BuildPrompt(family domain.Family, members []domain.Member, dynamics []domain.Dynamic, pref domain.Preference, recent []domain.Topic) string {
	names := make([]string, 0, len(members))
	for _, m := range members {
		names = append(names, fmt.Sprintf("%s(%s,%d岁,%s)", m.CallName, m.Role, m.Age, strings.Join(m.Traits, "/")))
	}
	updates := make([]string, 0, len(dynamics))
	for _, d := range dynamics {
		updates = append(updates, d.Title+":"+d.Detail)
	}
	recentNames := make([]string, 0, len(recent))
	for _, t := range recent {
		recentNames = append(recentNames, t.Theme)
	}
	return fmt.Sprintf("家庭=%s；成员=%s；动态=%s；语气=%s；最高敏感度=%s；禁忌=%s；近期主题=%s。请生成一个不重复、适合代际交流、可以在餐桌上自然回答的问题。", family.Name, strings.Join(names, "、"), strings.Join(updates, "；"), pref.Tone, pref.MaxSensitivity.String(), strings.Join(pref.ForbiddenTopics, "、"), strings.Join(recentNames, "、"))
}
