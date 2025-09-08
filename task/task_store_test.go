package task

import "testing"

func TestCreateTaskAddsTask(t *testing.T) {
	store := TaskStoreWithContent()

	// Count before
	before, _ := store.ListTasks()
	beforeCount := len(before)

	// Create new task
	created, err := store.CreateTask("Write unit tests", "show how store works")
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if created.ID == "" {
		t.Error("expected task to have an ID, got empty string")
	}

	// Count after
	after, _ := store.ListTasks()
	newCount := beforeCount + 1
	if len(after) != newCount {
		t.Errorf("expected %d tasks, got %d", newCount, len(after))
	}

}
