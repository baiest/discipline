package domain

import "time"

// User represents a bot user with their discipline stats.
type User struct {
	ID         int64
	TelegramID int64
	Username   string
	FirstName  string
	Points     int
	Streak     int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// TaskStatus represents the lifecycle state of a task.
type TaskStatus string

const (
	TaskStatusPending TaskStatus = "pending"
	TaskStatusDone    TaskStatus = "done"
	TaskStatusOverdue TaskStatus = "overdue"
)

// Task represents a trackable habit or to-do assigned to a user.
type Task struct {
	ID          int64
	UserID      int64
	Title       string
	Description string
	Points      int
	Status      TaskStatus
	DueAt       *time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Progress is an immutable log entry of a completed action or points adjustment.
type Progress struct {
	ID          int64
	UserID      int64
	TaskID      *int64
	Description string
	Points      int
	CreatedAt   time.Time
}

// Report is a read-only summary generated on demand for a user.
type Report struct {
	UserID       int64
	Username     string
	TotalPoints  int
	Streak       int
	TasksDone    int
	TasksPending int
	TasksOverdue int
	WeeklyPoints int
	GeneratedAt  time.Time
}
