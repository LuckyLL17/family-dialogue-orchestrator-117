package store

import (
	"f/internal/domain"
	"sort"
)

func (s *Store) SaveResponse(v domain.Response) error {
	return s.Write(func(st *State) error { st.Responses[v.ID] = v; return nil })
}
func (s *Store) Response(id string) (domain.Response, bool) {
	return readOne(s, func(st State) (domain.Response, bool) { value, ok := st.Responses[id]; return value, ok })
}
func (s *Store) Responses(topicID string) []domain.Response {
	out := []domain.Response{}
	_ = s.Read(func(st State) error {
		for _, v := range st.Responses {
			if v.TopicID == topicID {
				out = append(out, v)
			}
		}
		return nil
	})
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}
func (s *Store) ActiveResponse(topicID,
	memberID string,
) (domain.Response, bool) {
	var out domain.Response
	ok := false
	_ = s.Read(func(st State) error {
		for _, v := range st.Responses {
			if v.TopicID == topicID && v.MemberID == memberID && v.Status != domain.ResponseWithdrawn {
				out = v
				ok = true
				break
			}
		}
		return nil
	})
	return out, ok
}
func (s *Store) SaveAudio(v domain.AudioAsset) error {
	return s.Write(func(st *State) error { st.Audio[v.ID] = v; return nil })
}
func (s *Store) Audio(id string) (domain.AudioAsset, bool) {
	return readOne(s, func(st State) (domain.AudioAsset, bool) { value, ok := st.Audio[id]; return value, ok })
}
