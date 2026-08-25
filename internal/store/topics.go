package store

import (
	"f/internal/domain"
)

func (s *Store) Topic(id string) (domain.Topic, bool) {
	return readOne(s, func(st State) (domain.Topic, bool) { v, ok := st.Topics[id]; return v, ok })
}
func (s *Store) SaveTopic(v domain.Topic) error {
	return s.Write(func(st *State) error { st.Topics[v.ID] = v; return nil })
}
func (s *Store) Topics(familyID string) []domain.Topic {
	out := append([]domain.Topic{}, familyValues(s, familyID, func(values familyCollections) []domain.Topic { return values.topics })...)
	if out == nil {
		return []domain.Topic{}
	}
	sortTopics(out)
	return out
}
func (s *Store) TopicByDate(familyID,
	date string,
) (domain.Topic, bool) {
	var out domain.Topic
	ok := false
	_ = s.Read(func(st State) error {
		for _, v := range st.Topics {
			if v.FamilyID == familyID && v.DateKey == date && v.Status == domain.TopicActive {
				out = v
				ok = true
				break
			}
		}
		return nil
	})
	return out, ok
}
