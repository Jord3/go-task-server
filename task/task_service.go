package task

import (
	"errors"
	"example/task-server/event"
	"example/task-server/utils"
	"time"
)

var (
	ErrTaskNotFound      = errors.New("Task does not exists")
	ErrTaskAlreadyClosed = errors.New("Task is already closed")
)

// TaskService kapselt die Geschäftslogik.
type TaskService struct {
	taskStore TaskStore
	// REMOVE COUPLE BETWEEN TASKS and EVENTS !!
	eventService event.EventCaller
}

func NewTaskService(taskStore TaskStore) *TaskService {
	return &TaskService{
		taskStore:    taskStore,
		eventService: event.NewEventService("http://localhost:8080"),
	}
}

// Complete schließt einen Task ab.
// - existiert nicht  -> ErrTaskNotFound
// - schon geschlossen -> ErrTaskAlreadyClosed
// - ok               -> fertig und Task zurück
func (s *TaskService) Complete(id string) (*Task, error) {
	// load task
	t, err := s.taskStore.GetTask(id)
	if err != nil || t == nil {
		return nil, ErrTaskNotFound
	}

	// check if task is done
	if t.Done {
		return nil, ErrTaskAlreadyClosed
	}

	// set State and update Task
	t.CompletedAt = utils.PtrTime(time.Now().UTC())
	t.Done = true

	// events feuern...
	defer s.eventService.CallEvent("TaskCompleted", map[string]interface{}{
		"task-id": t.ID,
		"when":    t.CompletedAt,
	})

	// save updated task in store NOT IMPLEMENTED JET
	return s.taskStore.SaveChangedTask(t)
}
