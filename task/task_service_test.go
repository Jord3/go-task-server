package task

import (
	"testing"
	"time"
)

type mockEventCaller struct {
	calls   int
	lastID  string
	lastMap map[string]interface{}
	retStr  string
	retErr  error
}

func (m *mockEventCaller) CallEvent(id string, payload map[string]interface{}) (string, error) {
	m.calls++
	m.lastID = id
	m.lastMap = payload
	return m.retStr, m.retErr
}

func TestTaskService_Complete_OK_CallsEvent_AndPersists(t *testing.T) {
	store := TaskStoreWithContent()

	// explizit einen offenen Task anlegen
	created, err := store.CreateTask("close me", "demo")
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if created.Done {
		t.Fatalf("seeded task unexpectedly done")
	}

	// Service + Event-Mock
	svc := NewTaskService(store)
	ev := &mockEventCaller{}
	svc.eventService = ev // intern überschreiben, damit nichts echtes feuert

	// Act
	updated, err := svc.Complete(created.ID)
	if err != nil {
		t.Fatalf("Complete returned error: %v", err)
	}

	// Assert: Task ist abgeschlossen & gespeichert
	if !updated.Done || updated.CompletedAt == nil {
		t.Fatalf("expected Done=true and CompletedAt set, got %+v", updated)
	}
	// nochmal aus Store lesen
	got, err := store.GetTask(created.ID)
	if err != nil {
		t.Fatalf("GetTask after complete failed: %v", err)
	}
	if !got.Done || got.CompletedAt == nil {
		t.Fatalf("store did not persist completion, got %+v", got)
	}

	// Event wurde genau einmal gesendet und mit erwarteten Parametern
	if ev.calls != 1 {
		t.Fatalf("expected 1 event call, got %d", ev.calls)
	}
	if ev.lastID != "TaskCompleted" {
		t.Fatalf("expected event id 'TaskCompleted', got %q", ev.lastID)
	}
	if ev.lastMap["task-id"] != created.ID {
		t.Fatalf("expected payload task-id %q, got %v", created.ID, ev.lastMap["task-id"])
	}
	if _, ok := ev.lastMap["when"]; !ok {
		t.Fatalf("expected payload to have 'when'")
	}
}

func TestTaskService_Complete_NotFound_NoEvent(t *testing.T) {
	store := TaskStoreWithContent()

	svc := NewTaskService(store)
	ev := &mockEventCaller{}
	svc.eventService = ev

	_, err := svc.Complete("does-not-exist")
	if err != ErrTaskNotFound {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}
	if ev.calls != 0 {
		t.Fatalf("event must not be called on not-found, got %d", ev.calls)
	}
}

func TestTaskService_Complete_AlreadyClosed_NoEvent(t *testing.T) {
	store := TaskStoreWithContent()

	// Task anlegen und als bereits erledigt speichern
	tk, err := store.CreateTask("already done", "")
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	now := time.Now().UTC()
	tk.Done = true
	tk.CompletedAt = &now
	if _, err := store.SaveChangedTask(tk); err != nil {
		t.Fatalf("SaveChangedTask failed: %v", err)
	}

	svc := NewTaskService(store)
	ev := &mockEventCaller{}
	svc.eventService = ev

	_, err = svc.Complete(tk.ID)
	if err != ErrTaskAlreadyClosed {
		t.Fatalf("expected ErrTaskAlreadyClosed, got %v", err)
	}
	if ev.calls != 0 {
		t.Fatalf("event must not be called when already closed, got %d", ev.calls)
	}
}
