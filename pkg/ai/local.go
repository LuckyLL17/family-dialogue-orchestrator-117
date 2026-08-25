package ai

import (
	"f/internal/domain"
	"fmt"
	"strings"
)

type LocalGenerator struct{}

func (LocalGenerator) Generate(f domain.Family, members []domain.Member, dynamics []domain.Dynamic, pref domain.Preference, recent []domain.Topic) Candidate {
	hasParents := false
	hasYoung := false
	for _, m := range members {
		if strings.Contains(m.Role, "父") || strings.Contains(m.Role, "母") || m.Generation == 1 {
			hasParents = true
		}
		if m.Age < 30 {
			hasYoung = true
		}
	}
	dynamic := "最近家里发生的变化"
	if len(dynamics) > 0 {
		dynamic = dynamics[0].Title
	}
	title := "如果把家里的一个普通日子拍成电影，哪一幕最值得留下？"
	theme := "日常记忆"
	if hasParents && hasYoung {
		title = "爸妈年轻时最想去却没去成的地方，现在还想去吗？"
		theme = "代际愿望"
	}
	if dynamic != "最近家里发生的变化" {
		title = fmt.Sprintf("关于“%s”，你最期待接下来发生什么？", dynamic)
		theme = "家庭新章"
	}
	sensitivity := int(pref.MaxSensitivity)
	if sensitivity == 0 {
		sensitivity = 1
	}
	if sensitivity > 3 {
		sensitivity = 3
	}
	return Candidate{Theme: theme, Title: title, Background: fmt.Sprintf("这道题结合了%s的家庭成员结构和近期动态。", f.Name), Prompt: "可以先让最熟悉这段经历的人开头，再邀请一位平时比较少说话的成员接着讲。", Directions: []string{"分享一个具体的时间、地点或画面", "说说当时没有讲出口的感受", "邀请另一位成员补充自己记得的版本"}, Sensitivity: sensitivity}
}
