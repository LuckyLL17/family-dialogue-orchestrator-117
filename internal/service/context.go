package service

import (
	"f/internal/domain"
	"f/pkg/id"
	"strings"
	"time"
)

func (s *FamilyService) Preference(familyID string) domain.Preference {
	v, ok := s.db.Preference(familyID)
	if !ok {
		return domain.Preference{FamilyID: familyID, Tone: "温暖自然", MaxSensitivity: domain.SensitivityWarm, CooldownDays: 30, DailyEnabled: true}
	}
	return v
}
func (s *FamilyService) SavePreference(v domain.Preference) (domain.Preference, error) {
	if v.CooldownDays < 1 || v.CooldownDays > 365 {
		return v, domain.ErrInvalid
	}
	if v.MaxSensitivity < domain.SensitivityLight || v.MaxSensitivity > domain.SensitivityDeep {
		return v, domain.ErrInvalid
	}
	v.Tone = strings.TrimSpace(v.Tone)
	v.UpdatedAt = time.Now().UTC()
	return v, s.db.SavePreference(v)
}
func (s *FamilyService) AddDynamic(familyID,
	title,
	detail string,
	occurred time.Time,
) (domain.Dynamic, error) {
	if title == "" || detail == "" {
		return domain.Dynamic{}, domain.ErrInvalid
	}
	v := domain.Dynamic{ID: id.New("dyn"), FamilyID: familyID, Title: title, Detail: detail, OccurredOn: occurred, Active: true, CreatedAt: time.Now().UTC()}
	return v, s.db.SaveDynamic(v)
}
func (s *FamilyService) Dynamics(familyID string) []domain.Dynamic {
	values := s.db.Dynamics(familyID)
	return append([]domain.Dynamic{}, values...)
}
func (s *FamilyService) AddRelationship(familyID,
	from,
	to,
	kind string,
) (domain.Relationship, error) {
	if _, ok := s.db.Member(from); !ok {
		return domain.Relationship{}, domain.ErrNotFound
	}
	if _, ok := s.db.Member(to); !ok {
		return domain.Relationship{}, domain.ErrNotFound
	}
	v := domain.Relationship{ID: id.New("rel"), FamilyID: familyID, FromMemberID: from, ToMemberID: to, Kind: kind, CreatedAt: time.Now().UTC()}
	return v, s.db.SaveRelationship(v)
}
func (s *FamilyService) Relationships(familyID string) []domain.Relationship {
	return s.db.Relationships(familyID)
}
