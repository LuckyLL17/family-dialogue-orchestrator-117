package service

import (
	"fmt"
	"sort"
	"time"

	"f/internal/domain"
	"f/internal/store"
)

type GuideService struct {
	db       *store.Store
	families *FamilyService
	safety   *SafetyService
}

func NewGuideService(db *store.Store, families *FamilyService, safety *SafetyService) *GuideService {
	return &GuideService{db: db, families: families, safety: safety}
}

func (s *GuideService) Build(familyID,
	topicID string,
) (domain.TopicGuide, error) {
	topic, ok := s.db.Topic(topicID)
	if !ok || topic.FamilyID != familyID {
		return domain.TopicGuide{}, domain.ErrNotFound
	}
	if guide, exists := s.db.Guide(topicID); exists {
		return guide, nil
	}
	members := s.families.Members(familyID)
	responses := s.db.Responses(topicID)
	answered := map[string]bool{}
	for _, response := range responses {
		if response.Status == domain.ResponseConfirmed {
			answered[response.MemberID] = true
		}
	}
	order := make([]string, 0, len(members))
	sort.SliceStable(members, func(i, j int) bool { return members[i].Generation > members[j].Generation })
	followUps := []string{}
	for _, member := range members {
		order = append(order, member.ID)
		if !answered[member.ID] {
			followUps = append(followUps, s.safety.Invitation(member, len(responses)))
		}
	}
	if len(followUps) == 0 {
		followUps = []string{"请问有没有一个细节，是刚才的回答让你想起来的？", "如果把这段记忆交给下一代，你会保留哪一句？"}
	}
	guide := domain.TopicGuide{TopicID: topicID, FamilyID: familyID, Opening: s.opening(topic, members), FollowUps: followUps, PassPhrase: "可以先跳过，不需要解释。", PauseAdvice: "如果现场变得安静，可以先喝口水，再邀请愿意接着说的人。", ParticipantOrder: order, CreatedAt: time.Now().UTC()}
	return guide, s.db.SaveGuide(guide)
}

func (s *GuideService) opening(topic domain.Topic, members []domain.Member) string {
	if len(members) == 1 {
		return "先从一个具体的时间、地点或动作说起，不必马上总结意义。"
	}
	sort.SliceStable(members, func(i, j int) bool { return members[i].Generation < members[j].Generation })
	return fmt.Sprintf("可以请%s先讲自己的版本，再请%s补充不同的记忆。", members[0].CallName, members[len(members)-1].CallName)
}

func (s *GuideService) SaveForTopic(familyID,
	topicID string,
) (domain.TopicGuide, error) {
	return s.Build(familyID, topicID)
}
