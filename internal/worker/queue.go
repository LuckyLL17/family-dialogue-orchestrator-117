package worker

import (
	"context"
	"log"
	"time"

	"f/internal/domain"
	"f/internal/service"
	"f/internal/store"
	"f/pkg/metrics"
)

type Queue struct {
	db       *store.Store
	tasks    *service.TaskService
	audio    *service.AudioService
	books    *service.BookService
	metrics  *metrics.Registry
	interval time.Duration
}

func NewQueue(db *store.Store, tasks *service.TaskService, audio *service.AudioService, books *service.BookService, reg *metrics.Registry, interval time.Duration) *Queue {
	return &Queue{db: db, tasks: tasks, audio: audio, books: books, metrics: reg, interval: interval}
}

func (q *Queue) Run(ctx context.Context) {
	ticker := time.NewTicker(q.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			q.tick(now)
		}
	}
}

func (q *Queue) tick(now time.Time) {
	for _, task := range q.db.PendingTasks(now) {
		if task.ID == "" {
			continue
		}
		if task.Attempts >= task.MaxAttempts {
			log.Printf("skip exhausted task id=%s", task.ID)
			continue
		}
		claimed, err := q.tasks.Claim(task)
		if err != nil {
			continue
		}
		if err = q.execute(claimed); err != nil {
			q.metrics.TaskFailure()
			_, _ = q.tasks.Retry(claimed, err)
			log.Printf("task failed id=%s kind=%s error=%v", task.ID, task.Kind, err)
			continue
		}
		_, _ = q.tasks.Succeed(claimed)
	}
}

func (q *Queue) execute(task domain.Task) error {
	switch task.Kind {
	case "transcribe":
		asset, ok := q.db.Audio(task.ResourceID)
		if !ok {
			return domain.ErrNotFound
		}
		return q.audio.Transcribe(asset)
	case "annual_book":
		now := time.Now().UTC()
		_, err := q.books.Generate(task.FamilyID, now.Year())
		return err
	default:
		return domain.ErrInvalid
	}
}
