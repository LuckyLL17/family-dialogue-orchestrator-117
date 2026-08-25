package store

import "f/internal/domain"

func (s *Store) SaveInsight(v domain.ConversationInsight) error {
	return s.Write(func(st *State) error {
		st.Insights[v.ID] = v
		return nil
	})
}
func (s *Store) Insights(familyID string) []domain.ConversationInsight {
	return familyValues(s, familyID, func(values familyCollections) []domain.ConversationInsight { return values.insights })
}
func (s *Store) SavePlan(v domain.ConversationPlan) error {
	return s.Write(func(st *State) error {
		st.Plans[v.FamilyID] = v
		return nil
	})
}
func (s *Store) Plan(familyID string) (domain.ConversationPlan, bool) {
	return readOne(s, func(st State) (domain.ConversationPlan, bool) { value, ok := st.Plans[familyID]; return value, ok })
}
func (s *Store) SaveGuide(v domain.TopicGuide) error {
	return s.Write(func(st *State) error {
		st.Guides[v.TopicID] = v
		return nil
	})
}
func (s *Store) Guide(topicID string) (domain.TopicGuide, bool) {
	return readOne(s, func(st State) (domain.TopicGuide, bool) { value, ok := st.Guides[topicID]; return value, ok })
}
