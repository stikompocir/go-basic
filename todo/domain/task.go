package domain

import (
	"errors"
	"time"
)

// ID represents the unique identifier for a task.
type ID int

// Task represents a single item in the todo list.
type Task struct {
	ID          ID          `json:"id"`
	Description string      `json:"description"`
	Completed   bool        `json:"completed"`
	CreatedAt   time.Time   `json:"created_at"`
	Categories  []string    `json:"categories"`
	Priority    int         `json:"priority"`
	Deadline    *time.Time  `json:"deadline"`
	Recurring   string      `json:"recurring"`   // e.g., "daily", "weekly", "monthly"
	NextDueDate *time.Time  `json:"next_due_date"` // For recurring tasks
	ParentID    ID          `json:"parent_id"`   // For recurring tasks, to link to the original
}

var ErrTaskNotFound = errors.New("task not found")