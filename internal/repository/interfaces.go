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
	// IncrementStreak atomically adds 1 to the user's streak counter.
	IncrementStreak(ctx context.Context, userID int64) error
	// ResetStreak sets the user's streak counter to 0.
	ResetStreak(ctx context.Context, userID int64) error
	// FindByAuthUserID returns the bot user linked to the given auth service user.
	FindByAuthUserID(ctx context.Context, authUserID int64) (*domain.User, error)
	// SetAuthUserID links a bot user to an auth service user.
	SetAuthUserID(ctx context.Context, userID, authUserID int64) error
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
	// concurrent request won the race (TOCTOU protection). undoExpiresMinutes
	// controls how long the undo button remains active after completion.
	CompleteIfPending(ctx context.Context, id, userID int64, completedAt time.Time, undoExpiresMinutes int) (ok bool, err error)
	// FindDueAndUnreminded returns pending tasks whose due_at <= before and
	// whose reminded_at is NULL (notification not yet sent).
	FindDueAndUnreminded(ctx context.Context, before time.Time) ([]*domain.Task, error)
	// MarkReminded stamps reminded_at so the task is not re-notified.
	MarkReminded(ctx context.Context, taskID int64, at time.Time) error
	// ResetNagCycle sets reminded_at = now and nag_count = 0, restarting the
	// full reminder/nag cycle for recurring tasks each morning.
	ResetNagCycle(ctx context.Context, taskID int64, at time.Time) error
	// SnoozeTask pushes due_at forward and clears reminded_at so the
	// due-time notifier fires again after the snooze window.
	SnoozeTask(ctx context.Context, taskID, userID int64, until time.Time) error
	// FindPendingRecurringOverdue returns pending recurring tasks whose due_at is
	// in the past and reminded_at is not NULL (they have already been through at
	// least one reminder cycle). Used by the morning nag job to restart the nag
	// cycle each day.
	FindPendingRecurringOverdue(ctx context.Context) ([]*domain.Task, error)
	// FindNaggable returns pending tasks that have been ignored.
	// Non-recurring tasks: reminded before remindedBefore and nag_count < maxNags.
	// Recurring tasks: reminded before recurringRemindedBefore, no nag count cap.
	FindNaggable(ctx context.Context, remindedBefore time.Time, maxNags int, recurringRemindedBefore time.Time) ([]*domain.Task, error)
	// MarkNagged updates the last reminded time and increments the nag count.
	MarkNagged(ctx context.Context, taskID int64, at time.Time) error
	// MarkOverdue marks a task as overdue once it has reached its MaxNags.
	MarkOverdue(ctx context.Context, taskID int64) error
	// MarkFailed sets the task status to "failed" (ownership-checked).
	// Only pending tasks are affected; already-done tasks are left untouched.
	MarkFailed(ctx context.Context, taskID, userID int64) error
	// ReviveOverdue resets every overdue task back to pending so users get a
	// fresh chance each day. reminded_at and nag_count are cleared so the
	// reminder/nag cycle can fire again. Returns the number of revived tasks.
	ReviveOverdue(ctx context.Context) (int64, error)
	// ReopenIfDone atomically resets a done task back to pending only when its
	// current status is "done" and it belongs to userID. Returns false (no error)
	// when the task is not in done state or does not belong to the user.
	ReopenIfDone(ctx context.Context, taskID, userID int64) (ok bool, err error)
	// FindCompletedByUserID returns recently completed tasks for the user,
	// limited to those completed since the given time, ordered by completed_at DESC.
	FindCompletedByUserID(ctx context.Context, userID int64, limit int, since time.Time) ([]*domain.Task, error)
	// FindExistingOverdue returns all tasks currently with status = 'overdue'.
	// Used at midnight to include tasks the nag job already marked overdue before the reset runs.
	FindExistingOverdue(ctx context.Context) ([]*domain.Task, error)
	// SetLastMessageID stores the Telegram message ID of the last reminder/nag sent for a task.
	SetLastMessageID(ctx context.Context, taskID int64, messageID int) error
	// ClearLastMessageID removes the stored message ID (e.g. after editing the message away).
	ClearLastMessageID(ctx context.Context, taskID int64) error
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
	// FindUsersWithTaskCompletionSince returns distinct user IDs that have at least
	// one task-completion progress entry (task_id IS NOT NULL) since the given time.
	FindUsersWithTaskCompletionSince(ctx context.Context, since time.Time) ([]int64, error)
	// CountTaskCompletionsByUserSince returns a map of userID → completed task count
	// for all users who completed at least one task since the given time.
	CountTaskCompletionsByUserSince(ctx context.Context, since time.Time) (map[int64]int, error)
}

// HydrationRepository manages per-user daily water intake records.
type HydrationRepository interface {
	// Upsert inserts or replaces the habit row for the user.
	Upsert(ctx context.Context, h *domain.HydrationHabit) error
	// FindByUserID returns the user's hydration habit, or nil if not set.
	FindByUserID(ctx context.Context, userID int64) (*domain.HydrationHabit, error)
	// IncrementAndGet atomically increments current_count and returns the new
	// count together with the daily goal.
	IncrementAndGet(ctx context.Context, userID int64) (currentCount, goal int, err error)
	// ResetIfNewDay clears current_count and updates last_reset_date when today
	// (YYYY-MM-DD) differs from the stored value.
	ResetIfNewDay(ctx context.Context, userID int64, today string) error
	// SetNextRemindAt schedules the next reminder timestamp.
	SetNextRemindAt(ctx context.Context, userID int64, at time.Time) error
	// FindDueReminders returns habits whose next_remind_at <= now.
	FindDueReminders(ctx context.Context, now time.Time) ([]*domain.HydrationHabit, error)
}

// ExerciseSessionRepository manages per-user named exercise sessions.
// Multiple sessions per user are supported (e.g. "morning", "evening").
type ExerciseSessionRepository interface {
	// Create inserts a new session and sets its ID.
	Create(ctx context.Context, s *domain.ExerciseSession) error
	// FindByID returns the session by primary key, or nil if not found.
	FindByID(ctx context.Context, id int64) (*domain.ExerciseSession, error)
	// FindByUserAndName returns the named session for a user, or nil.
	FindByUserAndName(ctx context.Context, userID int64, name string) (*domain.ExerciseSession, error)
	// FindByUserID returns all sessions for the user ordered by exercise_time.
	FindByUserID(ctx context.Context, userID int64) ([]*domain.ExerciseSession, error)
	// FindAllEnabled returns all enabled sessions across all users.
	FindAllEnabled(ctx context.Context) ([]*domain.ExerciseSession, error)
	// Update persists schedule fields (exercise_time, duration_minutes, enabled).
	Update(ctx context.Context, s *domain.ExerciseSession) error
	// Delete removes the session (ownership-checked via userID).
	Delete(ctx context.Context, id, userID int64) error
	// MarkReminded stamps last_reminded_at and clears next_remind_at.
	MarkReminded(ctx context.Context, id int64, at time.Time) error
	// SetNextRemindAt schedules the next nag timestamp.
	SetNextRemindAt(ctx context.Context, id int64, at time.Time) error
	// MarkStarted records when the user pressed ▶ Start.
	MarkStarted(ctx context.Context, id int64, at time.Time) error
	// MarkCompleted clears exercise_started_at and records the completion time.
	MarkCompleted(ctx context.Context, id int64, at time.Time) error
	// UpdateEnabled enables or disables the session (ownership-checked via userID).
	UpdateEnabled(ctx context.Context, id, userID int64, enabled bool) error
}

// ReadingSessionRepository manages per-user named reading sessions.
// Multiple sessions per user are supported (e.g. "book1", "book2").
type ReadingSessionRepository interface {
	// Create inserts a new session and sets its ID.
	Create(ctx context.Context, s *domain.ReadingSession) error
	// FindByID returns the session by primary key, or nil if not found.
	FindByID(ctx context.Context, id int64) (*domain.ReadingSession, error)
	// FindByUserAndName returns the named session for a user, or nil.
	FindByUserAndName(ctx context.Context, userID int64, name string) (*domain.ReadingSession, error)
	// FindByUserID returns all sessions for the user ordered by reading_time.
	FindByUserID(ctx context.Context, userID int64) ([]*domain.ReadingSession, error)
	// FindAllEnabled returns all enabled sessions across all users.
	FindAllEnabled(ctx context.Context) ([]*domain.ReadingSession, error)
	// Update persists schedule fields (reading_time, duration_minutes, enabled).
	Update(ctx context.Context, s *domain.ReadingSession) error
	// Delete removes the session (ownership-checked via userID).
	Delete(ctx context.Context, id, userID int64) error
	// MarkReminded stamps last_reminded_at and clears next_remind_at.
	MarkReminded(ctx context.Context, id int64, at time.Time) error
	// SetNextRemindAt schedules the next nag timestamp.
	SetNextRemindAt(ctx context.Context, id int64, at time.Time) error
	// MarkStarted records when the user pressed ▶ Start.
	MarkStarted(ctx context.Context, id int64, at time.Time) error
	// MarkCompleted clears reading_started_at and records the completion time.
	MarkCompleted(ctx context.Context, id int64, at time.Time) error
	// UpdateEnabled enables or disables the session (ownership-checked via userID).
	UpdateEnabled(ctx context.Context, id, userID int64, enabled bool) error
}

// NotificationRepository manages the notification queue for real-time delivery.
type NotificationRepository interface {
	// Enqueue inserts a notification event into the queue.
	Enqueue(ctx context.Context, userID int64, eventType string, payload string) error
	// FetchPending returns up to limit undelivered events ordered by creation time.
	FetchPending(ctx context.Context, limit int) ([]*domain.NotificationEvent, error)
	// MarkDelivered marks the given event IDs as delivered.
	MarkDelivered(ctx context.Context, ids []int64) error
	// Cleanup deletes delivered events older than the given time.
	Cleanup(ctx context.Context, olderThan time.Time) error
}

// PomodoroRepository manages pomodoro work sessions.
type PomodoroRepository interface {
	// Create inserts a new session and sets its ID.
	Create(ctx context.Context, s *domain.PomodoroSession) error
	// FindByID returns the session, or nil if not found.
	FindByID(ctx context.Context, id int64) (*domain.PomodoroSession, error)
	// FindActiveByUserID returns the in-progress session (phase != done) for
	// the user, or nil if none.
	FindActiveByUserID(ctx context.Context, userID int64) (*domain.PomodoroSession, error)
	// Update persists all mutable fields (phase, current_pomodoro,
	// phase_started_at, message_id, updated_at).
	Update(ctx context.Context, s *domain.PomodoroSession) error
	// FindBreaksEndedBefore returns break-phase sessions whose phase_started_at
	// is older than before (5-minute break has elapsed).
	FindBreaksEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error)
	// FindFocusEndedBefore returns focus-phase sessions whose phase_started_at
	// is older than before (25-minute focus block has elapsed).
	FindFocusEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error)
}

// TagRepository manages user-defined task labels.
type TagRepository interface {
	// FindOrCreate gets a tag by name, creating it if it doesn't exist.
	FindOrCreate(ctx context.Context, userID int64, name string) (*domain.Tag, error)
	// SetTaskTags replaces all tags on a task with the given tag IDs.
	SetTaskTags(ctx context.Context, taskID int64, tagIDs []int64) error
	// AddTaskTag adds a single tag to a task (idempotent).
	AddTaskTag(ctx context.Context, taskID int64, tagID int64) error
	// FindByTaskID returns all tags for a task.
	FindByTaskID(ctx context.Context, taskID int64) ([]*domain.Tag, error)
	// PopulateTaskTags populates the Tags field on a slice of tasks (bulk operation).
	PopulateTaskTags(ctx context.Context, tasks []*domain.Task) error
	// FindByUserID returns all tags for a user.
	FindByUserID(ctx context.Context, userID int64) ([]*domain.Tag, error)
	// FindTasksByTag returns all tasks tagged with a specific tag name for the user.
	FindTasksByTag(ctx context.Context, userID int64, tagName string) ([]*domain.Task, error)
	// Delete removes a tag (cascade deletes task_tags).
	Delete(ctx context.Context, userID int64, name string) error
	// UpdateColor sets the color for a tag.
	UpdateColor(ctx context.Context, userID int64, name, color string) error
	// CountTasksByTag returns the count of pending tasks for each tag of the user.
	CountTasksByTag(ctx context.Context, userID int64) (map[string]int, error)
}
