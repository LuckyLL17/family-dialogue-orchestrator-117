package service

import (
	"sort"
	"strings"
	"time"

	"f/internal/domain"
	"f/internal/store"
)

type ReadinessService struct {
	db       *store.Store
	families *FamilyService
}

func NewReadinessService(db *store.Store, families *FamilyService) *ReadinessService {
	return &ReadinessService{db: db, families: families}
}

func (s *ReadinessService) Build(familyID string,
	now time.Time,
) (domain.ReadinessReport, error) {
	family, err := s.families.Get(familyID)
	if err != nil {
		return domain.ReadinessReport{}, err
	}
	members := s.families.Members(familyID)
	dynamics := s.families.Dynamics(familyID)
	preference := s.families.Preference(familyID)
	topics := s.db.Topics(familyID)
	responses := s.confirmedResponses(topics)
	dimensions := []domain.ReadinessDimension{
		s.memberDimension(members),
		s.relationshipDimension(familyID, members),
		s.dynamicDimension(dynamics, now),
		s.preferenceDimension(preference),
		s.conversationDimension(topics, responses),
		s.archiveDimension(responses),
	}
	for index := range dimensions {
		dimensions[index].Weight = readinessWeight(dimensions[index].Name)
	}
	score := weightedReadiness(dimensions)
	missing := missingPieces(dimensions)
	steps := s.recommendations(family, dimensions, missing, now)
	return domain.ReadinessReport{FamilyID: familyID, Score: score, Stage: readinessStage(score), Dimensions: dimensions, MissingPieces: missing, RecommendedSteps: steps, GeneratedAt: now.UTC()}, nil
}

func (s *ReadinessService) confirmedResponses(topics []domain.Topic) []domain.Response {
	items := []domain.Response{}
	for _, topic := range topics {
		for _, response := range s.db.Responses(topic.ID) {
			if response.Status == domain.ResponseConfirmed {
				items = append(items, response)
			}
		}
	}
	return items
}

func (s *ReadinessService) memberDimension(members []domain.Member) domain.ReadinessDimension {
	evidence := []string{}
	score := 0
	if len(members) > 0 {
		score += 35
		evidence = append(evidence, "已建立至少一位成员")
	}
	if len(members) >= 2 {
		score += 25
		evidence = append(evidence, "有两位以上成员可以形成对话回声")
	}
	for _, member := range members {
		if member.CallName != "" {
			score += 5
		}
		if member.Role != "" {
			score += 5
		}
		if len(member.Traits) > 0 {
			score += 5
		}
	}
	if score > 100 {
		score = 100
	}
	return domain.ReadinessDimension{Name: "成员档案", Score: score, Explanation: memberExplanation(score, len(members)), Evidence: evidence}
}

func (s *ReadinessService) relationshipDimension(familyID string, members []domain.Member) domain.ReadinessDimension {
	relations := s.families.Relationships(familyID)
	evidence := []string{}
	score := 10
	if len(relations) > 0 {
		score += 45
		evidence = append(evidence, "已记录成员之间的关系")
	}
	if len(members) >= 2 {
		score += 20
		evidence = append(evidence, "成员数量支持不同代际视角")
	}
	roles := map[string]bool{}
	for _, member := range members {
		roles[strings.TrimSpace(member.Role)] = true
	}
	if len(roles) >= 2 {
		score += 25
		evidence = append(evidence, "家庭角色不止一种")
	}
	return domain.ReadinessDimension{Name: "关系上下文", Score: clampScore(score), Explanation: relationshipExplanation(score), Evidence: evidence}
}

func (s *ReadinessService) dynamicDimension(dynamics []domain.Dynamic, now time.Time) domain.ReadinessDimension {
	evidence := []string{}
	score := 0
	fresh := 0
	for _, dynamic := range dynamics {
		age := now.Sub(dynamic.OccurredOn)
		if age < 0 {
			age = 0
		}
		if age <= 14*24*time.Hour {
			fresh++
		}
	}
	if len(dynamics) > 0 {
		score += 35
		evidence = append(evidence, "已记录家庭近期动态")
	}
	if fresh > 0 {
		score += 45
		evidence = append(evidence, "近两周仍有新鲜动态")
	}
	if len(dynamics) >= 3 {
		score += 20
		evidence = append(evidence, "动态样本足以支持连续话题")
	}
	return domain.ReadinessDimension{Name: "近期动态", Score: clampScore(score), Explanation: dynamicExplanation(score), Evidence: evidence}
}

func (s *ReadinessService) preferenceDimension(preference domain.Preference) domain.ReadinessDimension {
	evidence := []string{}
	score := 0
	if preference.Tone != "" {
		score += 25
		evidence = append(evidence, "已经选择对话语气")
	}
	if preference.MaxSensitivity >= domain.SensitivityLight && preference.MaxSensitivity <= domain.SensitivityDeep {
		score += 25
		evidence = append(evidence, "设置了敏感度边界")
	}
	if preference.CooldownDays > 0 {
		score += 20
		evidence = append(evidence, "设置了主题冷却窗口")
	}
	if len(preference.ForbiddenTopics) > 0 {
		score += 20
		evidence = append(evidence, "添加了家庭禁忌主题")
	}
	if preference.DailyEnabled {
		score += 10
	}
	return domain.ReadinessDimension{Name: "对话边界", Score: clampScore(score), Explanation: preferenceExplanation(score), Evidence: evidence}
}

func (s *ReadinessService) conversationDimension(topics []domain.Topic, responses []domain.Response) domain.ReadinessDimension {
	evidence := []string{}
	score := 0
	if len(topics) > 0 {
		score += 30
		evidence = append(evidence, "已经生成过至少一个话题")
	}
	if len(responses) > 0 {
		score += 35
		evidence = append(evidence, "存在确认回答")
	}
	if len(responses) >= 3 {
		score += 20
		evidence = append(evidence, "回答数量足以观察参与节奏")
	}
	if len(topics) >= 3 {
		score += 15
		evidence = append(evidence, "话题样本支持历史回顾")
	}
	return domain.ReadinessDimension{Name: "对话样本", Score: clampScore(score), Explanation: conversationExplanation(score), Evidence: evidence}
}

func (s *ReadinessService) archiveDimension(responses []domain.Response) domain.ReadinessDimension {
	evidence := []string{}
	score := 10
	if len(responses) > 0 {
		score += 40
		evidence = append(evidence, "回答可以进入年度回忆册")
	}
	long := 0
	for _, response := range responses {
		if len([]rune(response.Text)) >= 24 {
			long++
		}
	}
	if long > 0 {
		score += 30
		evidence = append(evidence, "已有可以沉淀为金句的完整回答")
	}
	if len(responses) >= 5 {
		score += 20
		evidence = append(evidence, "回答规模支持编辑精选")
	}
	return domain.ReadinessDimension{Name: "口述史沉淀", Score: clampScore(score), Explanation: archiveExplanation(score), Evidence: evidence}
}

func (s *ReadinessService) recommendations(family domain.Family, dimensions []domain.ReadinessDimension, missing []string, now time.Time) []domain.ReadinessStep {
	steps := []domain.ReadinessStep{}
	for _, item := range missing {
		steps = append(steps, recommendationFor(item, family.Name))
	}
	if len(steps) == 0 {
		steps = append(steps, domain.ReadinessStep{Priority: "maintain", Title: "保持每周一次的家庭对话", Reason: "当前档案已经足以支撑连续编排", Action: "在下一次聚餐打开今日话题，并邀请一位较少发言的成员先说。"})
	}
	if now.Weekday() == time.Sunday {
		steps = append(steps, domain.ReadinessStep{Priority: "today", Title: "把本周故事收进年度册", Reason: "周末适合整理一周的家庭片段", Action: "查看年度回忆册预览，确认本周最想留下的回答。"})
	}
	sort.SliceStable(steps, func(i, j int) bool {
		return readinessPriority(steps[i].Priority) < readinessPriority(steps[j].Priority)
	})
	return steps
}

func weightedReadiness(dimensions []domain.ReadinessDimension) int {
	total, weights := 0, 0
	for _, dimension := range dimensions {
		total += dimension.Score * dimension.Weight
		weights += dimension.Weight
	}
	if weights == 0 {
		return 0
	}
	return total / weights
}

func readinessWeight(name string) int {
	weights := map[string]int{"成员档案": 22, "关系上下文": 18, "近期动态": 15, "对话边界": 18, "对话样本": 17, "口述史沉淀": 10}
	return weights[name]
}

func readinessStage(score int) string {
	switch {
	case score >= 80:
		return "可以持续编排"
	case score >= 55:
		return "正在形成习惯"
	case score >= 30:
		return "需要补齐上下文"
	default:
		return "从家庭档案开始"
	}
}

func missingPieces(dimensions []domain.ReadinessDimension) []string {
	missing := []string{}
	for _, dimension := range dimensions {
		if dimension.Score < 45 {
			missing = append(missing, dimension.Name)
		}
	}
	return missing
}

func recommendationFor(name, familyName string) domain.ReadinessStep {
	steps := map[string]domain.ReadinessStep{
		"成员档案":  {Priority: "now", Title: "补充每个人的称呼和性格", Reason: "称呼与性格会影响话题的开场方式", Action: "在家庭档案中添加至少两位成员，并填写一个性格关键词。"},
		"关系上下文": {Priority: "now", Title: "记录一条成员关系", Reason: "关系边界能减少泛泛的问题", Action: "说明两位成员之间的关系，例如母女、兄妹或祖孙。"},
		"近期动态":  {Priority: "soon", Title: "写下一件最近发生的小事", Reason: "新鲜动态是定制话题最有价值的上下文", Action: "记录谁换了工作、搬家、旅行或最近在期待什么。"},
		"对话边界":  {Priority: "now", Title: "明确家里的聊天边界", Reason: "安全边界比更大胆的问题更重要", Action: "设置最高敏感度、冷却天数和不想触碰的主题。"},
		"对话样本":  {Priority: "soon", Title: "先完成三次轻量回答", Reason: "真实回答能让后续洞察不依赖猜测", Action: "每个人先用一句话回答，不要求一次讲完。"},
		"口述史沉淀": {Priority: "later", Title: "让回答变成可回看的片段", Reason: "较完整的回答才适合编辑成年度记忆", Action: "为一个回答补充时间、地点和当时的感受。"},
	}
	step := steps[name]
	if step.Title == "" {
		return domain.ReadinessStep{Priority: "later", Title: "为" + familyName + "保留一个新片段", Reason: "稳定的记录比一次性完成更重要", Action: "继续使用今日话题，等样本自然增长。"}
	}
	return step
}

func readinessPriority(value string) int {
	order := map[string]int{"now": 1, "today": 2, "soon": 3, "later": 4, "maintain": 5}
	if number, ok := order[value]; ok {
		return number
	}
	return 9
}

func clampScore(value int) int {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func memberExplanation(score, count int) string {
	if count == 0 {
		return "还没有成员，暂时无法生成真正属于这个家庭的话题。"
	}
	if score < 60 {
		return "成员已经出现，但称呼、角色或性格信息还不够完整。"
	}
	return "成员信息足以让问题从通用提问变成有称呼、有关系的邀请。"
}

func relationshipExplanation(score int) string {
	if score < 40 {
		return "先建立成员之间的关系，才能判断谁适合先开口。"
	}
	return "关系上下文正在帮助系统安排代际顺序和补充视角。"
}

func dynamicExplanation(score int) string {
	if score < 40 {
		return "没有新鲜动态时，话题只能更多依赖稳定的家庭记忆。"
	}
	return "近期动态可以让每天的问题回应正在发生的家庭生活。"
}

func preferenceExplanation(score int) string {
	if score < 50 {
		return "边界信息不足时，生成器会主动使用更轻的安全入口。"
	}
	return "语气、敏感度和冷却窗口已经形成可执行的家庭规则。"
}

func conversationExplanation(score int) string {
	if score < 40 {
		return "先留下几条真实回答，后续的脉搏和洞察才有依据。"
	}
	return "已有对话样本，可以开始观察参与覆盖和主题节奏。"
}

func archiveExplanation(score int) string {
	if score < 40 {
		return "现在更适合轻量记录，不急着编辑成完整故事。"
	}
	return "回答已经具备被年度回忆册筛选和回溯的基础。"
}
