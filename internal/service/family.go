package service

import (
	"f/internal/domain"
	"f/internal/store"
	"f/pkg/id"
	"strings"
	"time"
)

type FamilyService struct{ db *store.Store }

func NewFamilyService(db *store.Store) *FamilyService { return &FamilyService{db: db} }
func (s *FamilyService) Create(owner,
	name,
	motto string,
) (domain.Family, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Family{}, domain.ErrInvalid
	}
	now := time.Now().UTC()
	f := domain.Family{ID: id.New("fam"), Name: strings.TrimSpace(name), Motto: strings.TrimSpace(motto), CreatedBy: owner, CreatedAt: now, UpdatedAt: now}
	if err := s.db.SaveFamily(f); err != nil {
		return f, err
	}
	pref := domain.Preference{FamilyID: f.ID, Tone: "温暖自然", MaxSensitivity: domain.SensitivityWarm, CooldownDays: 30, DailyEnabled: true, SafeTopics: []string{"童年", "食物", "旅行", "小愿望"}, ForbiddenTopics: []string{}}
	return f, s.db.SavePreference(pref)
}
func (s *FamilyService) Get(id string) (domain.Family, error) {
	v, ok := s.db.Family(id)
	if !ok {
		return v, domain.ErrNotFound
	}
	return v, nil
}
func (s *FamilyService) Update(id,
	name,
	motto string,
) (domain.Family, error) {
	v, ok := s.db.Family(id)
	if !ok {
		return v, domain.ErrNotFound
	}
	if strings.TrimSpace(name) != "" {
		v.Name = strings.TrimSpace(name)
	}
	v.Motto = strings.TrimSpace(motto)
	v.UpdatedAt = time.Now().UTC()
	return v, s.db.SaveFamily(v)
}
func (s *FamilyService) Members(id string) []domain.Member {
	values := s.db.Members(id)
	for _, member := range s.db.Snapshot().Members {
		if member.FamilyID == id && !member.Active {
			values = append(values, member)
		}
	}
	return append([]domain.Member{}, values...)
}
func (s *FamilyService) AddMember(familyID,
	name,
	callName,
	role,
	occupation string,
	age,
	generation int,
	traits []string,
) (domain.Member, error) {
	if _, ok := s.db.Family(familyID); !ok || name == "" || age < 0 {
		return domain.Member{}, domain.ErrInvalid
	}
	now := time.Now().UTC()
	m := domain.Member{ID: id.New("mem"), FamilyID: familyID, Name: name, CallName: callName, Role: role, Occupation: occupation, Age: age, Generation: generation, Traits: traits, Active: true, CreatedAt: now, UpdatedAt: now}
	return m, s.db.SaveMember(m)
}
func (s *FamilyService) UpdateMember(m domain.Member) (domain.Member, error) {
	old, ok := s.db.Member(m.ID)
	if !ok || old.FamilyID != m.FamilyID {
		return m, domain.ErrNotFound
	}
	m.UpdatedAt = time.Now().UTC()
	m.Active = old.Active
	return m, s.db.SaveMember(m)
}
func (s *FamilyService) RemoveMember(familyID, id string) error {
	m, ok := s.db.Member(id)
	if !ok || m.FamilyID != familyID {
		return domain.ErrNotFound
	}
	m.Active = false
	return s.db.SaveMember(m)
}
