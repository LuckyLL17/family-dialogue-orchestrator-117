package store

import (
	"f/internal/domain"
)

func (s *Store) AppendEvent(v domain.ConversationEvent) error {
	return s.Write(func(st *State) error {
		st.Events[v.ID] = v
		return nil
	})
}
func (s *Store) Events(familyID string, limit int) []domain.ConversationEvent {
	out := familyValues(s, familyID, func(values familyCollections) []domain.ConversationEvent { return values.events })
	sortEvents(out)
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
