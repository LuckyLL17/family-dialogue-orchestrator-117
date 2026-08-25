package verification

import (
	"f/internal/domain"
	"f/internal/service"
	"f/internal/store"
	"path/filepath"
	"strings"
	"sync"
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

func TestBug010PendingAttemptsCapped(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
	}()
	wg.Wait()

	db := bugStore(t)
	now := time.Now().UTC()
	task := domain.Task{ID: "task-max", FamilyID: "fam", Kind: "transcribe", Status: domain.TaskFailed, Attempts: 3, MaxAttempts: 3, NextRunAt: now.Add(-time.Second)}
	if err := db.SaveTask(task); err != nil {
		t.Fatal(err)
	}
	if got := db.PendingTasks(now); len(got) != 0 {
		t.Fatalf("exhausted task remained pending: %+v", got)
	}
}

func TestBug010RegressionHealth(t *testing.T) {
	db := bugStore(t)
	if _, _ = bugFamily(t, db); db.Snapshot().Families == nil {
		t.Fatal("store should remain usable")
	}
}

var _ = strings.TrimSpace
var _ = time.UTC
var _ = domain.ErrInvalid

// source markers: tasks query queue
