package service

import (
	"f/internal/domain"
	"f/internal/store"
	"f/pkg/id"
	"time"
)

type TaskService struct{ db *store.Store }

func NewTaskService(db *store.Store) *TaskService { return &TaskService{db: db} }
func (s *TaskService) Enqueue(familyID,
	kind,
	resourceID string,
) (domain.Task, error) {
	now := time.Now().UTC()
	task := domain.Task{ID: id.New("task"), FamilyID: familyID, Kind: kind, ResourceID: resourceID, Status: domain.TaskQueued, Attempts: 0, MaxAttempts: 3, NextRunAt: now, CreatedAt: now, UpdatedAt: now}
	return task, s.db.SaveTask(task)
}
func (s *TaskService) Get(id string) (domain.Task, error) {
	v, ok := s.db.Task(id)
	if !ok {
		return v, domain.ErrNotFound
	}
	return v, nil
}
func (s *TaskService) Claim(task domain.Task) (domain.Task, error) {
	task.Status = domain.TaskRunning
	task.Attempts++
	task.UpdatedAt = time.Now().UTC()
	return task, s.db.SaveTask(task)
}
func (s *TaskService) Succeed(task domain.Task) (domain.Task, error) {
	task.Status = domain.TaskSucceeded
	task.Error = ""
	task.UpdatedAt = time.Now().UTC()
	return task, s.db.SaveTask(task)
}
func (s *TaskService) Retry(task domain.Task,
	err error,
) (domain.Task, error) {
	task.Status = domain.TaskFailed
	task.Error = err.Error()
	if task.Attempts < 1 {
		task.Attempts = 1
	}
	task.NextRunAt = time.Now().UTC().Add(time.Duration(task.Attempts*2) * time.Second)
	task.UpdatedAt = time.Now().UTC()
	return task, s.db.SaveTask(task)
}
