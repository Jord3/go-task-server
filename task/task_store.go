package task

import (
	"sync"
	"time"

	"example/task-server/utils"

	"github.com/google/uuid"
)

/*** Store abstraction ***/
type TaskStore interface {
	ListTasks() ([]*Task, error)
	GetTask(id string) (*Task, error)
	CreateTask(title, desc string) (*Task, error)
	CompleteTask(id string) (*Task, error)
	SaveChangedTask(task *Task) (*Task, error)
}

/*** In-memory implementation ***/
type InMemoryStore struct {
	mu    sync.RWMutex
	tasks map[string]*Task
}

func TaskStoreWithContent() *InMemoryStore {
	s := &InMemoryStore{tasks: make(map[string]*Task)}
	now := time.Now().UTC()
	t1 := &Task{
		ID:          uuid.NewString(),
		Title:       "Create a Task-Server in GO-LANG",
		Description: "It should be possible to create tasks, query singular tasks and complete tasks. Data may be stored in memory. ",
		Done:        true,
		CreatedAt:   now.Add(-90 * time.Minute),
		CompletedAt: utils.PtrTime(now.Add(-30 * time.Minute)),
	}
	t2 := &Task{
		ID:          uuid.NewString(),
		Title:       "Call other API",
		Description: "When a task is completed, an event should be sent using the d.velop actions API. Find the documentation here: https://help.d-velop.de/dev/documentation/dvelop-actions  a. Sending an event requires an authorization header. For the implementation assume a dummy authorization. Describe how you would obtain a valid authorization token. Find the docs here: https://help.dvelop.de/dev/documentation/identityprovider  ",
		Done:        false,
		CreatedAt:   now.Add(-90 * time.Minute),
	}
	t3 := &Task{
		ID:          uuid.NewString(),
		Title:       "Be a good developer write Tests",
		Description: "Provide unit tests for the most relevant success and error cases. ",
		Done:        false,
		CreatedAt:   now.Add(-120 * time.Minute),
	}
	s.tasks[t1.ID] = t1
	s.tasks[t2.ID] = t2
	s.tasks[t3.ID] = t3
	return s
}

func (s *InMemoryStore) ListTasks() ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		out = append(out, t)
	}
	return out, nil
}

func (s *InMemoryStore) GetTask(id string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return nil, utils.ErrNotFound
	}
	return t, nil
}

func (s *InMemoryStore) CreateTask(title, desc string) (*Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	t := &Task{
		ID:          uuid.NewString(),
		Title:       title,
		Description: desc,
		Done:        false,
		CreatedAt:   now,
	}
	s.tasks[t.ID] = t
	return t, nil
}

func (s *InMemoryStore) CompleteTask(id string) (*Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[id]
	if !ok {
		return nil, utils.ErrNotFound
	}
	if !t.Done {
		t.Done = true
		now := time.Now().UTC()
		t.CompletedAt = &now
	}
	return t, nil
}

func (s *InMemoryStore) SaveChangedTask(task *Task) (*Task, error) {
	return task, nil
}
