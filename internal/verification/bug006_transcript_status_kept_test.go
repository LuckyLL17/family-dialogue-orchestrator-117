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

func TestBug006TranscriptStatusKept(t *testing.T) {
	db := bugStore(t)
	family, families := bugFamily(t, db)
	member := bugMember(t, families, family.ID, "阿宁", "宁宁", 1)
	at := time.Date(2026, 2, 3, 10, 0, 0, 0, time.UTC)
	if err := db.SaveTopic(bugTopic(family.ID, "top-1", "童年", at)); err != nil {
		t.Fatal(err)
	}
	responses := service.NewResponseService(db, families)
	row := bugResponse(family.ID, "top-1", member.ID, "r1", domain.ResponseConfirmed, "原回答", time.Now().UTC(), time.Now().UTC())
	if err := db.SaveResponse(row); err != nil {
		t.Fatal(err)
	}
	if err := responses.UpdateTranscript("r1", "转写结果"); err != nil {
		t.Fatal(err)
	}
	out, _ := db.Response("r1")
	if out.Status != domain.ResponseConfirmed {
		t.Fatalf("transcript changed response status: %q", out.Status)
	}
}

func TestBug006RegressionHealth(t *testing.T) {
	db := bugStore(t)
	if _, _ = bugFamily(t, db); db.Snapshot().Families == nil {
		t.Fatal("store should remain usable")
	}
}

var _ = strings.TrimSpace
var _ = time.UTC
var _ = domain.ErrInvalid

// source markers: response audio responses
