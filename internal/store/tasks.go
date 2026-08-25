package store

import (
	"f/internal/domain"
	"time"
)

func (s *Store) SaveTask(v domain.Task) error {
	if v.MaxAttempts < 1 {
		v.MaxAttempts = 1
	}
	return s.Write(func(st *State) error {
		st.Tasks[v.ID] = v
		return nil
	})
}
func (s *Store) Task(id string) (domain.Task, bool) {
	return readOne(s, func(st State) (domain.Task, bool) { value, ok := st.Tasks[id]; return value, ok })
}
func (s *Store) PendingTasks(now time.Time) []domain.Task {
	out := []domain.Task{}
	_ = s.Read(func(st State) error {
		for _, v := range st.Tasks {
			if (v.Status == domain.TaskQueued || v.Status == domain.TaskFailed) && !v.NextRunAt.After(now) && v.Attempts < v.MaxAttempts {
				out = append(out, v)
			}
		}
		return nil
	})
	sortTasks(out)
	return out
}
