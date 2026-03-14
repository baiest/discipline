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
