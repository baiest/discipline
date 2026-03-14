package repository

import (
	"context"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

// UserRepository defines persistence operations for users.
type UserRepository interface {
	FindByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error)
	FindByID(ctx context.Context, id int64) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
	FindAll(ctx context.Context) ([]*domain.User, error)
}

// TaskRepository defines persistence operations for tasks.
type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	FindByID(ctx context.Context, id int64) (*domain.Task, error)
	FindByUserID(ctx context.Context, userID int64) ([]*domain.Task, error)
	FindPendingByUserID(ctx context.Context, userID int64) ([]*domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id int64) error
	FindOverdue(ctx context.Context, before time.Time) ([]*domain.Task, error)
	// CompleteIfPending atomically marks the task done only when its current
	// status is not already "done". Returns false (no error) if another
	// concurrent request won the race (TOCTOU protection).
	CompleteIfPending(ctx context.Context, id, userID int64, completedAt time.Time) (ok bool, err error)
	// FindDueAndUnreminded returns pending tasks whose due_at <= before and
	// whose reminded_at is NULL (notification not yet sent).
	FindDueAndUnreminded(ctx context.Context, before time.Time) ([]*domain.Task, error)
	// MarkReminded stamps reminded_at so the task is not re-notified.
	MarkReminded(ctx context.Context, taskID int64, at time.Time) error
	// SnoozeTask pushes due_at forward and clears reminded_at so the
	// due-time notifier fires again after the snooze window.
	SnoozeTask(ctx context.Context, taskID, userID int64, until time.Time) error
	// FindNaggable returns pending tasks that were reminded before remindedBefore
	// and are still not completed — i.e., the user has ignored the reminder.
	FindNaggable(ctx context.Context, remindedBefore time.Time, maxNags int) ([]*domain.Task, error)
	// MarkNagged updates the last reminded time and increments the nag count.
	MarkNagged(ctx context.Context, taskID int64, at time.Time) error
	// MarkOverdue marks a task as overdue once it has reached its MaxNags.
	MarkOverdue(ctx context.Context, taskID int64) error
	// MarkFailed sets the task status to "failed" (ownership-checked).
	// Only pending tasks are affected; already-done tasks are left untouched.
	MarkFailed(ctx context.Context, taskID, userID int64) error
}

// UserRepository defines persistence operations for users.
// AddPoints atomically increments (or decrements) a user's point balance using
// a single UPDATE, eliminating the read-modify-write race.
type AtomicPointsRepository interface {
	AddPoints(ctx context.Context, userID int64, delta int) error
}

// ProgressRepository defines persistence operations for progress log entries.
type ProgressRepository interface {
	Create(ctx context.Context, p *domain.Progress) error
	FindByUserID(ctx context.Context, userID int64) ([]*domain.Progress, error)
	FindByUserIDSince(ctx context.Context, userID int64, since time.Time) ([]*domain.Progress, error)
	SumPointsByUserIDSince(ctx context.Context, userID int64, since time.Time) (int, error)
}
