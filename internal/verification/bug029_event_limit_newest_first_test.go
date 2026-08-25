package verification

import (
	"f/internal/domain"
	"f/internal/service"
	"f/internal/store"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func bugStore(t *testing.T) *store.Store {
	t.Helper()
	db, err := store.New(filepath.Join(t.TempDir(), "family.json"))
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func bugFamily(t *testing.T, db *store.Store) (domain.Family, *service.FamilyService) {
	t.Helper()
	families := service.NewFamilyService(db)
	family, err := families.Create("owner", "山风一家", "慢慢说")
	if err != nil {
		t.Fatal(err)
	}
	return family, families
}

func bugMember(t *testing.T, families *service.FamilyService, familyID, name, call string, generation int) domain.Member {
	t.Helper()
	member, err := families.AddMember(familyID, name, call, "成员", "", 30, generation, []string{"耐心"})
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func bugTopic(familyID, id, theme string, at time.Time) domain.Topic {
	return domain.Topic{ID: id, FamilyID: familyID, DateKey: at.Format("2006-01-02"), Theme: theme, Title: theme + "话题", Prompt: "说说一个具体片段", Status: domain.TopicActive, CreatedAt: at, ActivatedAt: at}
}

func bugResponse(familyID, topicID, memberID, id, status, text string, created, confirmed time.Time) domain.Response {
	return domain.Response{ID: id, FamilyID: familyID, TopicID: topicID, MemberID: memberID, Status: status, Text: text, Version: 1, CreatedAt: created, UpdatedAt: created, ConfirmedAt: confirmed}
}

func TestBug029EventLimitNewestFirst(t *testing.T) {
	db := bugStore(t)
	family, _ := bugFamily(t, db)
	events := service.NewEventService(db)
	early := time.Now().UTC().Add(-time.Hour)
	late := early.Add(30 * time.Minute)
	if _, err := events.Append(family.ID, "", "old", "topic", "old", nil); err != nil {
		t.Fatal(err)
	}
	row, _ := db.Events(family.ID, 0)[0], true
	row.OccurredAt = early
	if err := db.AppendEvent(row); err != nil {
		t.Fatal(err)
	}
	newer, err := events.Append(family.ID, "", "new", "topic", "new", nil)
	if err != nil {
		t.Fatal(err)
	}
	newer.OccurredAt = late
	if err := db.AppendEvent(newer); err != nil {
		t.Fatal(err)
	}
	recent := events.Recent(family.ID, 1)
	if len(recent) != 1 || recent[0].Kind != "new" {
		t.Fatalf("wrong recent event: %+v", recent)
	}
}

func TestBug029RegressionHealth(t *testing.T) {
	db := bugStore(t)
	if _, _ = bugFamily(t, db); db.Snapshot().Families == nil {
		t.Fatal("store should remain usable")
	}
}

var _ = strings.TrimSpace
var _ = time.UTC
var _ = domain.ErrInvalid

// source markers: query events context_handler
