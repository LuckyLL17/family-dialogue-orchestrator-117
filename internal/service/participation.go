package service

import (
	"sort"
	"strings"
	"time"

	"f/internal/domain"
	"f/internal/store"
)

type ParticipationService struct {
	db       *store.Store
	families *FamilyService
	safety   *SafetyService
}

func NewParticipationService(db *store.Store, families *FamilyService, safety *SafetyService) *ParticipationService {
	return &ParticipationService{db: db, families: families, safety: safety}
}

func (s *ParticipationService) Matrix(familyID string,
	now time.Time,
) (domain.ParticipationMatrix, error) {
	if _, err := s.families.Get(familyID); err != nil {
		return domain.ParticipationMatrix{}, err
	}
	members := activeMembers(s.families.Members(familyID))
	topics := s.db.Topics(familyID)
	matrix := domain.ParticipationMatrix{FamilyID: familyID, Members: []domain.ParticipationMember{}, Topics: []domain.ParticipationTopic{}, Cells: []domain.ParticipationCell{}, InvitationPlan: []domain.InvitationSuggestion{}, GeneratedAt: now.UTC()}
	memberMap := memberNames(members)
	answers := map[string][]domain.Response{}
	for _, topic := range topics {
		responses := confirmed(s.db.Responses(topic.ID))
		answers[topic.ID] = responses
		matrix.Topics = append(matrix.Topics, topicParticipation(topic, responses, len(members)))
		for _, member := range members {
			matrix.Cells = append(matrix.Cells, participationCell(member.ID, topic.ID, responses))
		}
	}
	for _, member := range members {
		matrix.Members = append(matrix.Members, memberParticipation(member, topics, answers))
	}
	matrix.Coverage = matrixCoverage(matrix.Members, len(topics))
	matrix.InvitationPlan = s.invitationPlan(familyID, members, topics, matrix.Cells, memberMap, now)
	sort.Slice(matrix.Members, func(i, j int) bool { return matrix.Members[i].AnswerCount > matrix.Members[j].AnswerCount })
	sort.Slice(matrix.Topics, func(i, j int) bool { return matrix.Topics[i].DateKey > matrix.Topics[j].DateKey })
	return matrix, nil
}

func (s *ParticipationService) InvitationPlan(familyID string,
	now time.Time,
) ([]domain.InvitationSuggestion, error) {
	matrix, err := s.Matrix(familyID, now)
	if err != nil {
		return nil, err
	}
	return matrix.InvitationPlan, nil
}

func activeMembers(input []domain.Member) []domain.Member {
	members := make([]domain.Member, 0, len(input))
	for _, member := range input {
		if member.Active {
			members = append(members, member)
		}
	}
	return members
}

func memberNames(members []domain.Member) map[string]string {
	result := map[string]string{}
	for _, member := range members {
		name := strings.TrimSpace(member.CallName)
		if name == "" {
			name = member.Name
		}
		result[member.ID] = name
	}
	return result
}

func confirmed(responses []domain.Response) []domain.Response {
	items := make([]domain.Response, 0, len(responses))
	for _, response := range responses {
		if response.Status == domain.ResponseConfirmed {
			items = append(items, response)
		}
	}
	return items
}

func topicParticipation(topic domain.Topic, responses []domain.Response, memberCount int) domain.ParticipationTopic {
	completion := 0.0
	if memberCount > 0 {
		completion = float64(uniqueMemberCount(responses)) / float64(memberCount)
	}
	return domain.ParticipationTopic{TopicID: topic.ID, DateKey: topic.DateKey, Theme: topic.Theme, Title: topic.Title, AnsweredCount: len(responses), MemberCount: memberCount, Completion: completion}
}

func participationCell(memberID, topicID string, responses []domain.Response) domain.ParticipationCell {
	for _, response := range responses {
		if response.MemberID == memberID {
			return domain.ParticipationCell{MemberID: memberID, TopicID: topicID, Status: response.Status, Version: response.Version, UpdatedAt: response.UpdatedAt}
		}
	}
	return domain.ParticipationCell{MemberID: memberID, TopicID: topicID, Status: "missing"}
}

func memberParticipation(member domain.Member, topics []domain.Topic, answers map[string][]domain.Response) domain.ParticipationMember {
	count := 0
	last := time.Time{}
	for _, topic := range topics {
		for _, response := range answers[topic.ID] {
			if response.MemberID != member.ID {
				continue
			}
			count++
			if response.ConfirmedAt.After(last) {
				last = response.ConfirmedAt
			}
		}
	}
	coverage := 0.0
	if len(topics) > 0 {
		coverage = float64(count) / float64(len(topics))
	}
	voice := "安静观察者"
	switch {
	case count >= 5:
		voice = "稳定讲述者"
	case count >= 2:
		voice = "逐渐打开的声音"
	case count == 1:
		voice = "已经留下第一声"
	}
	return domain.ParticipationMember{MemberID: member.ID, Name: displayName(member), AnswerCount: count, TopicCount: len(topics), LastAnswered: last, Coverage: coverage, Voice: voice}
}

func uniqueMemberCount(responses []domain.Response) int {
	seen := map[string]bool{}
	for _, response := range responses {
		seen[response.MemberID] = true
	}
	return len(seen)
}

func matrixCoverage(members []domain.ParticipationMember, topicCount int) float64 {
	if len(members) == 0 || topicCount == 0 {
		return 0
	}
	total := 0.0
	for _, member := range members {
		total += member.Coverage
	}
	return total / float64(len(members))
}

func (s *ParticipationService) invitationPlan(familyID string, members []domain.Member, topics []domain.Topic, cells []domain.ParticipationCell, names map[string]string, now time.Time) []domain.InvitationSuggestion {
	if len(topics) == 0 {
		return []domain.InvitationSuggestion{}
	}
	latest := topics[0]
	plan := []domain.InvitationSuggestion{}
	for _, member := range members {
		cell := findCell(cells, member.ID, latest.ID)
		if cell.Status != "missing" {
			continue
		}
		priority := invitationPriority(member, topics, cells)
		message := s.invitationMessage(member, latest, priority)
		plan = append(plan, domain.InvitationSuggestion{MemberID: member.ID, Member: names[member.ID], TopicID: latest.ID, Message: message, Reason: invitationReason(member, topics, cells), Priority: priority})
	}
	if len(plan) == 0 && len(members) > 0 {
		first := members[0]
		plan = append(plan, domain.InvitationSuggestion{MemberID: first.ID, Member: names[first.ID], TopicID: latest.ID, Message: "邀请一位成员补充刚才最有共鸣的一句。", Reason: "每个人都有回答后，可以进入相互回应阶段。", Priority: 4})
	}
	sort.SliceStable(plan, func(i, j int) bool { return plan[i].Priority < plan[j].Priority })
	return plan
}

func findCell(cells []domain.ParticipationCell, memberID, topicID string) domain.ParticipationCell {
	for _, cell := range cells {
		if cell.MemberID == memberID && cell.TopicID == topicID {
			return cell
		}
	}
	return domain.ParticipationCell{Status: "missing"}
}

func invitationPriority(member domain.Member, topics []domain.Topic, cells []domain.ParticipationCell) int {
	answerCount := 0
	for _, cell := range cells {
		if cell.MemberID == member.ID && cell.Status == domain.ResponseConfirmed {
			answerCount++
		}
	}
	if answerCount == 0 && len(topics) >= 2 {
		return 1
	}
	if answerCount == 0 {
		return 2
	}
	if answerCount == 1 {
		return 3
	}
	return 5
}

func (s *ParticipationService) invitationMessage(member domain.Member, topic domain.Topic, priority int) string {
	if s.safety != nil {
		return s.safety.Invitation(member, priority-1) + " 今天可以从“" + topic.Theme + "”这道题开始。"
	}
	return "可以邀请" + displayName(member) + "先回答“" + topic.Title + "”。"
}

func invitationReason(member domain.Member, topics []domain.Topic, cells []domain.ParticipationCell) string {
	answers := 0
	for _, cell := range cells {
		if cell.MemberID == member.ID && cell.Status == domain.ResponseConfirmed {
			answers++
		}
	}
	if answers == 0 && len(topics) > 1 {
		return "连续多个话题没有留下回答，适合用一句话的轻入口邀请。"
	}
	if answers == 0 {
		return "还没有回答记录，可以先从不需要解释背景的画面开始。"
	}
	return "已经回答过，可以邀请补充另一个不同版本。"
}

func displayName(member domain.Member) string {
	if strings.TrimSpace(member.CallName) != "" {
		return member.CallName
	}
	return member.Name
}
