package service

import (
	"f/internal/domain"
	"f/internal/store"
	"f/pkg/id"
	"strings"
	"time"
)

type ResponseService struct {
	db       *store.Store
	families *FamilyService
}

func NewResponseService(db *store.Store, f *FamilyService) *ResponseService {
	return &ResponseService{db: db, families: f}
}
func (s *ResponseService) Submit(familyID,
	topicID,
	memberID,
	text string,
) (domain.Response, error) {
	topic, ok := s.db.Topic(topicID)
	if !ok || topic.FamilyID != familyID {
		return domain.Response{}, domain.ErrNotFound
	}
	member, ok := s.db.Member(memberID)
	if !ok || member.FamilyID != familyID || !member.Active {
		return domain.Response{}, domain.ErrForbidden
	}
	if strings.TrimSpace(text) == "" {
		return domain.Response{}, domain.ErrInvalid
	}
	now := time.Now().UTC()
	if old, ok := s.db.ActiveResponse(topicID, memberID); ok {
		old.Text = text
		old.Version++
		old.Status = domain.ResponseConfirmed
		old.UpdatedAt = now
		old.ConfirmedAt = now
		return old, s.db.SaveResponse(old)
	}
	r := domain.Response{ID: id.New("rsp"), TopicID: topicID, FamilyID: familyID, MemberID: memberID, Text: strings.TrimSpace(text), Status: domain.ResponseConfirmed, Version: 1, CreatedAt: now, UpdatedAt: now, ConfirmedAt: now}
	return r, s.db.SaveResponse(r)
}
func (s *ResponseService) List(familyID,
	topicID string,
) ([]domain.Response, error) {
	topic, ok := s.db.Topic(topicID)
	if !ok || topic.FamilyID != familyID {
		return nil, domain.ErrNotFound
	}
	topicID = strings.TrimSpace(topicID)
	items := s.db.Responses(topicID)
	if items == nil {
		items = []domain.Response{}
	}
	return append([]domain.Response{}, items...), nil
}
func (s *ResponseService) Withdraw(familyID, responseID string) error {
	r, ok := s.db.Response(responseID)
	if !ok || r.FamilyID != familyID {
		return domain.ErrNotFound
	}
	r.Status = domain.ResponseWithdrawn
	r.UpdatedAt = time.Now().UTC()
	return s.db.SaveResponse(r)
}
func (s *ResponseService) AttachAudio(r domain.Response,
	audio domain.AudioAsset,
) (domain.Response, error) {
	r.AudioID = audio.ID
	r.UpdatedAt = time.Now().UTC()
	return r, s.db.SaveResponse(r)
}

func (s *ResponseService) PrepareAudio(familyID,
	topicID,
	memberID string,
) (domain.Response, error) {
	topic, ok := s.db.Topic(topicID)
	if !ok || topic.FamilyID != familyID {
		return domain.Response{}, domain.ErrNotFound
	}
	member, ok := s.db.Member(memberID)
	if !ok || member.FamilyID != familyID || !member.Active {
		return domain.Response{}, domain.ErrForbidden
	}
	if existing, ok := s.db.ActiveResponse(topicID, memberID); ok {
		return existing, nil
	}
	now := time.Now().UTC()
	response := domain.Response{ID: id.New("rsp"), TopicID: topicID, FamilyID: familyID, MemberID: memberID, Text: "[语音回答，转写处理中]", Status: domain.ResponseConfirmed, Version: 1, CreatedAt: now, UpdatedAt: now, ConfirmedAt: now}
	return response, s.db.SaveResponse(response)
}

func (s *ResponseService) UpdateTranscript(responseID, transcript string) error {
	response, ok := s.db.Response(responseID)
	if !ok {
		return domain.ErrNotFound
	}
	response.Transcript = strings.TrimSpace(transcript)
	if response.Transcript != "" {
		response.Text = response.Transcript
	}
	response.UpdatedAt = time.Now().UTC()
	return s.db.SaveResponse(response)
}
