package service

import (
	"sort"
	"strings"
	"time"

	"f/internal/domain"
	"f/internal/store"
)

type CompareService struct {
	db       *store.Store
	families *FamilyService
}

func NewCompareService(db *store.Store, families *FamilyService) *CompareService {
	return &CompareService{db: db, families: families}
}
func (s *CompareService) ByTopic(familyID,
	topicID string,
) (domain.ResponseComparison, error) {
	topic, ok := s.db.Topic(topicID)
	if !ok || topic.FamilyID != familyID {
		return domain.ResponseComparison{}, domain.ErrNotFound
	}
	return s.collect(familyID, topic.Theme), nil
}
func (s *CompareService) ByTheme(familyID,
	theme string,
) (domain.ResponseComparison, error) {
	if _, err := s.families.Get(familyID); err != nil {
		return domain.ResponseComparison{}, err
	}
	return s.collect(familyID, theme), nil
}
func (s *CompareService) collect(familyID, theme string) domain.ResponseComparison {
	members := s.families.Members(familyID)
	names := map[string]string{}
	for _, m := range members {
		names[m.ID] = m.CallName
	}
	snapshots := []domain.ComparisonSnapshot{}
	years := map[int]bool{}
	topicCount := 0
	responses := 0
	for _, topic := range s.db.Topics(familyID) {
		if topic.Theme != theme {
			continue
		}
		topicCount++
		for _, row := range s.db.Responses(topic.ID) {
			if row.Status != domain.ResponseConfirmed {
				continue
			}
			responses++
			year := row.ConfirmedAt.Year()
			years[year] = true
			quote := row.Text
			if len(quote) > 100 {
				quote = quote[:100] + "…"
			}
			snapshots = append(snapshots, domain.ComparisonSnapshot{Year: year, TopicTitle: topic.Title, MemberName: names[row.MemberID], Quote: quote, SourceTopicID: topic.ID, SourceResponseID: row.ID})
		}
	}
	sort.Slice(snapshots, func(i, j int) bool { return snapshots[i].Year > snapshots[j].Year })
	if snapshots == nil {
		snapshots = []domain.ComparisonSnapshot{}
	}
	yearList := []int{}
	for y := range years {
		yearList = append(yearList, y)
	}
	sort.Ints(yearList)
	return domain.ResponseComparison{Theme: theme, TopicCount: topicCount, ResponseCount: responses, Years: yearList, Snapshots: snapshots, Contrast: s.contrast(snapshots), GeneratedAt: time.Now().UTC()}
}
func (s *CompareService) contrast(rows []domain.ComparisonSnapshot) string {
	if len(rows) < 2 {
		return "还需要至少两条确认回答，才能比较同一主题在不同时间的变化。"
	}
	first := strings.TrimSpace(rows[0].Quote)
	last := strings.TrimSpace(rows[len(rows)-1].Quote)
	return "较早的回答更像在保存一个当时的画面；最近的回答则补充了新的关系和感受。可以把两条回答一起读给家人听，邀请他们说说变化。" + "（从“" + first + "”到“" + last + "”）"
}
