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
	Tags        []string // tag names to assign to the task
}

// TaskService manages task lifecycle.
type TaskService interface {
	CreateTask(ctx context.Context, input CreateTaskInput) (*domain.Task, error)
	// FindByID returns a single task by ID, or nil if not found.
	FindByID(ctx context.Context, taskID int64) (*domain.Task, error)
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
	// ResetNagCycle sets reminded_at = now and nag_count = 0 for recurring tasks,
	// restarting the full reminder/nag cycle each morning.
	ResetNagCycle(ctx context.Context, taskID int64) error
	// SnoozeTask pushes the task's due time forward by 5 minutes and clears
	// reminded_at so the notifier fires again. userID is required for ownership check.
	SnoozeTask(ctx context.Context, taskID, userID int64) error
	// MarkNagged updates the last reminded time and increments the nag count.
	MarkNagged(ctx context.Context, taskID int64) error
	// MarkOverdue marks a task as overdue once it has reached its MaxNags.
	MarkOverdue(ctx context.Context, taskID int64) error
	// FindPendingRecurringOverdue returns recurring pending tasks that have
	// already been reminded and are past their due time. Used by the morning
	// nag job to restart the nag cycle each day.
	FindPendingRecurringOverdue(ctx context.Context) ([]*domain.Task, error)
	// FindNaggable returns pending tasks that have been reminded but not completed.
	// Non-recurring tasks: ignored for longer than olderThan, capped at maxNags.
	// Recurring tasks: ignored for longer than recurringOlderThan, no cap.
	FindNaggable(ctx context.Context, olderThan time.Duration, maxNags int, recurringOlderThan time.Duration) ([]*domain.Task, error)
	// FailTask marks a task as failed (user explicitly said they can't do it).
	// The task is hidden from the list and never nagged again. No points awarded.
	FailTask(ctx context.Context, taskID, userID int64) error
	ListPendingTasks(ctx context.Context, userID int64) ([]*domain.Task, error)
	ListAllTasks(ctx context.Context, userID int64) ([]*domain.Task, error)
	// ReopenTask reverts a completed task back to pending, deducts the points
	// that were previously awarded, and logs a reversal progress entry.
	ReopenTask(ctx context.Context, taskID, userID int64) (*domain.Task, error)
	// ListRecentlyCompleted returns recently completed tasks for the user,
	// limited to the given limit and only those completed since the given time.
	ListRecentlyCompleted(ctx context.Context, userID int64, limit int, since time.Time) ([]*domain.Task, error)
	// SetLastMessageID stores the Telegram message ID of the last reminder/nag for the task.
	SetLastMessageID(ctx context.Context, taskID int64, messageID int) error
	// ClearLastMessageID removes the stored message ID.
	ClearLastMessageID(ctx context.Context, taskID int64) error
}

// PointsService manages manual points adjustments and penalties.
type PointsService interface {
	AwardPoints(ctx context.Context, userID int64, points int, reason string) error
	DeductPoints(ctx context.Context, userID int64, points int, reason string) error
}

// ReportService generates aggregated progress reports.
type ReportService interface {
	GenerateReport(ctx context.Context, userID int64) (*domain.Report, error)
	// GetDailyPoints returns the sum of points earned by the user since the given time.
	GetDailyPoints(ctx context.Context, userID int64, since time.Time) (int, error)
}

// HydrationService manages daily water intake tracking per user.
type HydrationService interface {
	// SetGoal upserts the user's daily water goal and schedules the first reminder.
	SetGoal(ctx context.Context, userID int64, glassesPerDay int) error
	// DrinkGlass increments today's count (resetting on day rollover) and
	// returns (newCount, goal, goalReached).
	DrinkGlass(ctx context.Context, userID int64, today string) (current int, goal int, goalReached bool, err error)
	// SnoozeReminder pushes next_remind_at forward by snoozeMinutes.
	SnoozeReminder(ctx context.Context, userID int64, snoozeMinutes int) error
	// GetHabit returns the user's hydration habit, or nil if not configured.
	GetHabit(ctx context.Context, userID int64) (*domain.HydrationHabit, error)
	// FindDueReminders returns all habits whose reminder is now due.
	FindDueReminders(ctx context.Context) ([]*domain.HydrationHabit, error)
	// SetNextRemindAt updates next_remind_at after a reminder has been sent.
	SetNextRemindAt(ctx context.Context, userID int64, at time.Time) error
}

// ExerciseService manages named exercise sessions per user.
// Multiple sessions are supported (e.g. "morning", "evening").
type ExerciseService interface {
	// AddSession creates a new named exercise session for the user.
	AddSession(ctx context.Context, userID int64, name, timeHHMM string, durationMinutes int) error
	// RemoveSession deletes the named session (ownership-checked).
	RemoveSession(ctx context.Context, userID int64, name string) error
	// GetSession returns the named session, or nil if not found.
	GetSession(ctx context.Context, userID int64, name string) (*domain.ExerciseSession, error)
	// FindByID returns a session by primary key, or nil.
	FindByID(ctx context.Context, sessionID int64) (*domain.ExerciseSession, error)
	// ListSessions returns all sessions for the user.
	ListSessions(ctx context.Context, userID int64) ([]*domain.ExerciseSession, error)
	// FindAllEnabled returns all enabled sessions across all users (used by the scheduler).
	FindAllEnabled(ctx context.Context) ([]*domain.ExerciseSession, error)
	// EnableSession turns on reminders for the named session.
	EnableSession(ctx context.Context, userID int64, name string) error
	// DisableSession turns off reminders for the named session without deleting it.
	DisableSession(ctx context.Context, userID int64, name string) error
	// MarkReminded stamps last_reminded_at and clears next_remind_at for the session.
	MarkReminded(ctx context.Context, sessionID int64) error
	// SnoozeReminder sets next_remind_at = now + snoozeMinutes for the session.
	SnoozeReminder(ctx context.Context, sessionID int64, snoozeMinutes int) error
	// SetNextRemindAt sets next_remind_at to an explicit time for the session.
	SetNextRemindAt(ctx context.Context, sessionID int64, at time.Time) error
	// StartSession records exercise_started_at = now for the session.
	StartSession(ctx context.Context, sessionID int64) error
	// CompleteSession clears exercise_started_at and records completion for the session.
	CompleteSession(ctx context.Context, sessionID int64) error
}

// ReadingService manages named reading sessions per user.
// Multiple sessions are supported (e.g. "book1", "book2").
type ReadingService interface {
	// AddSession creates a new named reading session for the user (duration is always 30 min).
	AddSession(ctx context.Context, userID int64, name, timeHHMM string) error
	// RemoveSession deletes the named session (ownership-checked).
	RemoveSession(ctx context.Context, userID int64, name string) error
	// GetSession returns the named session, or nil if not found.
	GetSession(ctx context.Context, userID int64, name string) (*domain.ReadingSession, error)
	// FindByID returns a session by primary key, or nil.
	FindByID(ctx context.Context, sessionID int64) (*domain.ReadingSession, error)
	// ListSessions returns all sessions for the user.
	ListSessions(ctx context.Context, userID int64) ([]*domain.ReadingSession, error)
	// FindAllEnabled returns all enabled sessions across all users (used by the scheduler).
	FindAllEnabled(ctx context.Context) ([]*domain.ReadingSession, error)
	// EnableSession turns on reminders for the named session.
	EnableSession(ctx context.Context, userID int64, name string) error
	// DisableSession turns off reminders for the named session without deleting it.
	DisableSession(ctx context.Context, userID int64, name string) error
	// MarkReminded stamps last_reminded_at and clears next_remind_at for the session.
	MarkReminded(ctx context.Context, sessionID int64) error
	// SnoozeReminder sets next_remind_at = now + snoozeMinutes for the session.
	SnoozeReminder(ctx context.Context, sessionID int64, snoozeMinutes int) error
	// SetNextRemindAt sets next_remind_at to an explicit time for the session.
	SetNextRemindAt(ctx context.Context, sessionID int64, at time.Time) error
	// StartSession records reading_started_at = now for the session.
	StartSession(ctx context.Context, sessionID int64) error
	// CompleteSession clears reading_started_at and records completion for the session.
	CompleteSession(ctx context.Context, sessionID int64) error
}

// PomodoroService manages pomodoro work sessions.
type PomodoroService interface {
	// StartSession creates a new session in the waiting phase. Returns an error
	// if the user already has an active session.
	StartSession(ctx context.Context, userID, chatID int64, totalMinutes int) (*domain.PomodoroSession, error)
	// StartFocus transitions a waiting session to focus (user pressed Start).
	// Validates ownership. Returns the updated session.
	StartFocus(ctx context.Context, sessionID, userID int64) (*domain.PomodoroSession, error)
	// StartBreak transitions a focus session to break (called by ticker when
	// the focus timer expires). No ownership check — internal use only.
	StartBreak(ctx context.Context, sessionID int64) (*domain.PomodoroSession, error)
	// AdvanceToWaiting increments current_pomodoro and transitions break →
	// waiting so the user can press Start for the next block.
	AdvanceToWaiting(ctx context.Context, sessionID int64) (*domain.PomodoroSession, error)
	// CompleteSession marks the session done and awards all points at once.
	CompleteSession(ctx context.Context, sessionID int64) (*domain.PomodoroSession, error)
	// FindActiveSession returns the user's in-progress session, or nil.
	FindActiveSession(ctx context.Context, userID int64) (*domain.PomodoroSession, error)
	// FindFocusEndedBefore returns focus sessions whose 25-min timer has elapsed.
	FindFocusEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error)
	// FindBreaksEndedBefore returns break sessions whose 5-min timer has elapsed.
	FindBreaksEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error)
}

// TagService manages user-defined task labels.
type TagService interface {
	// GetUserTags returns all tags for a user.
	GetUserTags(ctx context.Context, userID int64) ([]*domain.Tag, error)
	// GetTaskTags returns all tags for a specific task.
	GetTaskTags(ctx context.Context, taskID int64) ([]*domain.Tag, error)
	// CreateTag creates a new tag for the user (or returns existing tag if already exists).
	CreateTag(ctx context.Context, userID int64, tagName string) (*domain.Tag, error)
	// SetTagsOnTask replaces all tags on a task with the given tag names.
	SetTagsOnTask(ctx context.Context, userID, taskID int64, tagNames []string) error
	// AddTagToTask adds a tag to a task by name (creates tag if it doesn't exist).
	AddTagToTask(ctx context.Context, userID, taskID int64, tagName string) error
	// DeleteTag removes a tag and all its associations.
	DeleteTag(ctx context.Context, userID int64, tagName string) error
	// UpdateTagColor sets the color for a tag.
	UpdateTagColor(ctx context.Context, userID int64, tagName, color string) error
	// FindTasksByTag returns all tasks with a specific tag for the user.
	FindTasksByTag(ctx context.Context, userID int64, tagName string) ([]*domain.Task, error)
	// GetTagStats returns statistics for a tag.
	GetTagStats(ctx context.Context, userID int64, tagName string) (*domain.TagStats, error)
	// CountTasksByTag returns pending task counts grouped by tag.
	CountTasksByTag(ctx context.Context, userID int64) (map[string]int, error)
	// PopulateTaskTags populates the Tags field on a slice of tasks (bulk operation).
	PopulateTaskTags(ctx context.Context, tasks []*domain.Task) error
}
