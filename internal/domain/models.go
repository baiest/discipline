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
	AuthUserID *int64 // linked auth service user; nil = not linked
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// TaskStatus represents the lifecycle state of a task.
type TaskStatus string

const (
	TaskStatusPending TaskStatus = "pending"
	TaskStatusDone    TaskStatus = "done"
	TaskStatusOverdue TaskStatus = "overdue"
	// TaskStatusFailed is set when the user explicitly marks a task as
	// "can't do it now". The task is hidden from lists and never nagged again.
	TaskStatusFailed TaskStatus = "failed"
)

// Recurrence defines how often a task repeats after completion.
type Recurrence string

const (
	RecurrenceNone      Recurrence = ""
	RecurrenceDaily     Recurrence = "daily"
	RecurrenceWeekly    Recurrence = "weekly"
	RecurrenceBiweekly  Recurrence = "biweekly"
	RecurrenceMonthly   Recurrence = "monthly"
)

// Task represents a trackable habit or to-do assigned to a user.
type Task struct {
	ID            int64
	UserID        int64
	Title         string
	Description   string
	Points        int
	Status        TaskStatus
	Recurrence    Recurrence
	DueAt         *time.Time
	CompletedAt   *time.Time
	RemindedAt    *time.Time // set when the due-time notification has been sent
	NagCount      int        // number of nag messages sent; resets to 0 on snooze
	UndoExpiresAt *time.Time // deadline after which the task cannot be reopened via undo
	LastMessageID *int       // Telegram message ID of the last reminder/nag sent; used to edit it away on the next nag
	Tags          []string   // tag names; populated on read, not persisted in the tasks row
	CreatedAt     time.Time
	UpdatedAt     time.Time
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
	FirstName    string
	TotalPoints  int
	Streak       int
	TasksDone    int
	TasksPending int
	TasksOverdue int
	WeeklyPoints int
	// Habit counters for the last 7 days.
	WeeklyHydrationGlasses int
	WeeklyExerciseSessions int
	WeeklyPomodoroBlocks   int
	GeneratedAt            time.Time
}

// ReadingSession represents a scheduled daily reading habit.
type ReadingSession struct {
	ID               int64
	UserID           int64
	Name             string
	ReadingTime      string    // HH:MM
	DurationMinutes  int
	Enabled          bool
	NextRemindAt     *time.Time
	LastRemindedAt   *time.Time
	ReadingStartedAt *time.Time
	LastCompletedAt  *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Tag represents a user-defined label for tasks.
type Tag struct {
	ID     int64
	UserID int64
	Name   string
	Color  string // stored but not displayed yet; for future web/app UI
}

// TagStats represents statistics for a tag.
type TagStats struct {
	TagName     string
	Total       int
	Done        int
	Failed      int
	Pending     int
	TotalPoints int
}
