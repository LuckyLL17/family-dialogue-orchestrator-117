package store

import (
	"f/internal/domain"
	"strings"
)

func (s *Store) Family(id string) (domain.Family, bool) {
	return readOne(s, func(st State) (domain.Family, bool) { v, ok := st.Families[id]; return v, ok })
}
func (s *Store) SaveFamily(v domain.Family) error {
	v.Name = strings.TrimSpace(v.Name)
	v.Motto = strings.TrimSpace(v.Motto)
	return s.Write(func(st *State) error {
		st.Families[v.ID] = v
		return nil
	})
}
func (s *Store) Members(familyID string) []domain.Member {
	return familyValues(s, familyID, func(values familyCollections) []domain.Member { return values.members })
}
func (s *Store) Member(id string) (domain.Member, bool) {
	return readOne(s, func(st State) (domain.Member, bool) { v, ok := st.Members[id]; return v, ok })
}
func (s *Store) SaveMember(v domain.Member) error {
	return s.Write(func(st *State) error { st.Members[v.ID] = v; return nil })
}
func (s *Store) Relationships(familyID string) []domain.Relationship {
	return familyValues(s, familyID, func(values familyCollections) []domain.Relationship { return values.relationships })
}
func (s *Store) SaveRelationship(v domain.Relationship) error {
	return s.Write(func(st *State) error { st.Relationships[v.ID] = v; return nil })
}
func (s *Store) Dynamics(familyID string) []domain.Dynamic {
	return familyValues(s, familyID, func(values familyCollections) []domain.Dynamic { return values.dynamics })
}
func (s *Store) SaveDynamic(v domain.Dynamic) error {
	return s.Write(func(st *State) error { st.Dynamics[v.ID] = v; return nil })
}
func (s *Store) Preference(familyID string) (domain.Preference, bool) {
	return readOne(s, func(st State) (domain.Preference, bool) { v, ok := st.Preferences[familyID]; return v, ok })
}
func (s *Store) SavePreference(v domain.Preference) error {
	return s.Write(func(st *State) error { st.Preferences[v.FamilyID] = v; return nil })
}
