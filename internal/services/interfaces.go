package services

import (
	"context"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

// UserService manages user lifecycle and profile sync.
type UserService interface {
	// GetOrCreate returns the user by Telegram ID, creating them if they don't exist.
	GetOrCreate(ctx context.Context, telegramID int64, username, firstName string) (*domain.User, error)
	GetByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	AllUsers(ctx context.Context) ([]*domain.User, error)
}

// CreateTaskInput carries all parameters for task creation.
type CreateTaskInput struct {
	UserID      int64
	Title       string
	Description string
	Points      int
	Recurrence  domain.Recurrence
	DueAt       *time.Time
}

// TaskService manages task lifecycle.
type TaskService interface {
	CreateTask(ctx context.Context, input CreateTaskInput) (*domain.Task, error)
	// CompleteTask marks the task done, logs a progress entry, awards points,
	// and schedules the next occurrence for recurring tasks.
	CompleteTask(ctx context.Context, taskID, userID int64) (*domain.Task, error)
	// DeleteTask permanently removes a task that belongs to userID.
	DeleteTask(ctx context.Context, taskID, userID int64) error
	// FindDueAndUnreminded returns all pending tasks (across all users) whose
	// due time has passed and whose reminder has not been sent yet.
	FindDueAndUnreminded(ctx context.Context) ([]*domain.Task, error)
	// MarkReminded stamps the task so it is not re-notified.
	MarkReminded(ctx context.Context, taskID int64) error
	// SnoozeTask pushes the task's due time forward by 5 minutes and clears
	// reminded_at so the notifier fires again. userID is required for ownership check.
	SnoozeTask(ctx context.Context, taskID, userID int64) error
	// MarkNagged updates the last reminded time and increments the nag count.
	MarkNagged(ctx context.Context, taskID int64) error
	// MarkOverdue marks a task as overdue once it has reached its MaxNags.
	MarkOverdue(ctx context.Context, taskID int64) error
	// FindNaggable returns pending tasks that have been reminded but not completed
	// for longer than the given duration — i.e., tasks the user is ignoring.
	FindNaggable(ctx context.Context, olderThan time.Duration, maxNags int) ([]*domain.Task, error)
	// FailTask marks a task as failed (user explicitly said they can't do it).
	// The task is hidden from the list and never nagged again. No points awarded.
	FailTask(ctx context.Context, taskID, userID int64) error
	ListPendingTasks(ctx context.Context, userID int64) ([]*domain.Task, error)
	ListAllTasks(ctx context.Context, userID int64) ([]*domain.Task, error)
}

// PointsService manages manual points adjustments and penalties.
type PointsService interface {
	AwardPoints(ctx context.Context, userID int64, points int, reason string) error
	DeductPoints(ctx context.Context, userID int64, points int, reason string) error
}

// ReportService generates aggregated progress reports.
type ReportService interface {
	GenerateReport(ctx context.Context, userID int64) (*domain.Report, error)
}
