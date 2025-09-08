package task

import "time"

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"createdAt"`
	// * pointer because its nullable
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}
