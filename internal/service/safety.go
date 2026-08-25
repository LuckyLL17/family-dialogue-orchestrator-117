package service

import (
	"strings"
	"time"

	"f/internal/domain"
)

type SafetyService struct{}

func NewSafetyService() *SafetyService { return &SafetyService{} }

func (s *SafetyService) Check(title, prompt string, pref domain.Preference, members []domain.Member) domain.SafetyDecision {
	combined := strings.ToLower(strings.TrimSpace(title + " " + prompt))
	decision := domain.SafetyDecision{Allowed: true, Level: "normal", CheckedAt: time.Now().UTC()}
	for _, word := range pref.ForbiddenTopics {
		word = strings.TrimSpace(strings.ToLower(word))
		if word == "" || !strings.Contains(combined, word) {
			continue
		}
		decision.Allowed = false
		decision.Level = "blocked"
		decision.Reasons = append(decision.Reasons, "命中了家庭设置中的禁忌主题："+word)
		decision.Suggestions = append(decision.Suggestions, "可以把问题改成对具体生活片段的描述，而不是追问敏感结论")
	}
	if len(members) == 0 {
		decision.Allowed = false
		decision.Level = "incomplete"
		decision.Reasons = append(decision.Reasons, "尚未建立家庭成员档案")
		decision.Suggestions = append(decision.Suggestions, "先添加至少一位家庭成员，再生成定制话题")
	}
	if len(combined) > 180 {
		decision.Level = "review"
		decision.Reasons = append(decision.Reasons, "问题文本过长，容易变成连续追问")
		decision.Suggestions = append(decision.Suggestions, "把一个问题拆成一个画面或一个时间点")
	}
	return decision
}

func (s *SafetyService) Classify(topic domain.Topic, pref domain.Preference) string {
	if topic.Sensitivity > pref.MaxSensitivity {
		return "above_preference"
	}
	if topic.Sensitivity == domain.SensitivityDeep {
		return "deep"
	}
	if topic.Sensitivity == domain.SensitivityWarm {
		return "warm"
	}
	return "light"
}

func (s *SafetyService) Invitation(member domain.Member, recentAnswers int) string {
	if recentAnswers == 0 {
		return member.CallName + "可以先说一个不需要解释太多的具体画面。"
	}
	if recentAnswers < 2 {
		return member.CallName + "可以补充一个和前面不同的版本。"
	}
	return member.CallName + "可以回应刚才哪一句最有共鸣。"
}
