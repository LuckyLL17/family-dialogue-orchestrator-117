package service

import (
	"time"

	"f/internal/domain"
	"f/internal/store"
	"f/pkg/id"
)

type EventService struct{ db *store.Store }

func NewEventService(db *store.Store) *EventService { return &EventService{db: db} }

func (s *EventService) Append(familyID,
	actorID,
	kind,
	resourceType,
	resourceID string,
	payload map[string]string,
) (domain.ConversationEvent, error) {
	if familyID == "" || kind == "" || resourceType == "" {
		return domain.ConversationEvent{}, domain.ErrInvalid
	}
	event := domain.ConversationEvent{ID: id.New("evt"), FamilyID: familyID, ActorID: actorID, Kind: kind, ResourceType: resourceType, ResourceID: resourceID, Payload: payload, OccurredAt: time.Now().UTC()}
	return event, s.db.AppendEvent(event)
}

func (s *EventService) Recent(familyID string, limit int) []domain.ConversationEvent {
	events := s.db.Events(familyID, limit)
	return append([]domain.ConversationEvent{}, events...)
}

func (s *EventService) CountByKind(familyID string) map[string]int {
	counts := map[string]int{}
	for _, event := range s.db.Events(familyID, 0) {
		counts[event.Kind]++
	}
	return counts
}
