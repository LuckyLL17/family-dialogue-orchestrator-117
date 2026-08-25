package store

import (
	"sort"
	"time"

	"f/internal/domain"
)

type familyCollections = struct {
	members       []domain.Member
	relationships []domain.Relationship
	dynamics      []domain.Dynamic
	topics        []domain.Topic
	responses     []domain.Response
	events        []domain.ConversationEvent
	insights      []domain.ConversationInsight
}

func collectFamily(st State, familyID string) familyCollections {
	result := familyCollections{}
	for _, value := range st.Members {
		if value.FamilyID == familyID && value.Active {
			result.members = append(result.members, value)
		}
	}
	for _, value := range st.Relationships {
		if value.FamilyID == familyID {
			result.relationships = append(result.relationships, value)
		}
	}
	for _, value := range st.Dynamics {
		if value.FamilyID == familyID && value.Active {
			result.dynamics = append(result.dynamics, value)
		}
	}
	for _, value := range st.Topics {
		if value.FamilyID == familyID {
			result.topics = append(result.topics, value)
		}
	}
	for _, value := range st.Responses {
		if value.FamilyID == familyID {
			result.responses = append(result.responses, value)
		}
	}
	for _, value := range st.Events {
		if value.FamilyID == familyID {
			result.events = append(result.events, value)
		}
	}
	for _, value := range st.Insights {
		if value.FamilyID == familyID {
			result.insights = append(result.insights, value)
		}
	}
	return result
}

func sortTopics(values []domain.Topic) {
	sort.Slice(values, func(i, j int) bool { return values[i].CreatedAt.After(values[j].CreatedAt) })
}

func sortResponses(values []domain.Response) {
	sort.SliceStable(values, func(i, j int) bool {
		if values[i].CreatedAt.Equal(values[j].CreatedAt) {
			return values[i].ID < values[j].ID
		}
		return values[i].CreatedAt.Before(values[j].CreatedAt)
	})
}

func sortEvents(values []domain.ConversationEvent) {
	sort.Slice(values, func(i, j int) bool { return values[i].OccurredAt.After(values[j].OccurredAt) })
}

func sortTasks(values []domain.Task) {
	sort.Slice(values, func(i, j int) bool { return values[i].NextRunAt.Before(values[j].NextRunAt) })
}

func dueTask(value domain.Task, now time.Time) bool {
	return (value.Status == domain.TaskQueued || value.Status == domain.TaskFailed) && !value.NextRunAt.After(now) && value.Attempts < value.MaxAttempts
}

func familyValues[T any](s *Store, familyID string, pick func(familyCollections) []T) []T {
	var out []T
	_ = s.Read(func(st State) error { out = pick(collectFamily(st, familyID)); return nil })
	return out
}
