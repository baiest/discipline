package domain

import "time"

// HydrationHabit tracks a user's daily water intake goal and progress.
// One row per user; current_count resets every day.
type HydrationHabit struct {
	ID            int64
	UserID        int64
	DailyGoal     int        // target glasses per day (1 glass = 250 ml)
	CurrentCount  int        // glasses consumed today
	LastResetDate string     // YYYY-MM-DD in app timezone; used to detect day rollover
	NextRemindAt  *time.Time // when to fire the next hydration reminder
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// ExerciseSession stores one named exercise slot for a user (e.g. "morning",
// "evening"). Multiple sessions per user are supported; each carries its own
// reminder and live-session state.
type ExerciseSession struct {
	ID                int64      `json:"id"`
	UserID            int64      `json:"-"`
	Name              string     `json:"name"`               // user-defined label, e.g. "morning"
	ExerciseTime      string     `json:"exercise_time"`      // HH:MM in configured app timezone
	DurationMinutes   int        `json:"duration_minutes"`   // session length in minutes
	Enabled           bool       `json:"enabled"`
	NextRemindAt      *time.Time `json:"-"`
	LastRemindedAt    *time.Time `json:"-"`
	ExerciseStartedAt *time.Time `json:"exercise_started_at"`
	LastCompletedAt   *time.Time `json:"last_completed_at"`
	CreatedAt         time.Time  `json:"-"`
	UpdatedAt         time.Time  `json:"-"`
}

// PomodoroPhase is the current state within a pomodoro session.
type PomodoroPhase string

const (
	PomodoroWaiting PomodoroPhase = "waiting" // session created or break ended; waiting for user to press Start
	PomodoroFocus   PomodoroPhase = "focus"   // user pressed Start; 25-min timer running
	PomodoroBreak   PomodoroPhase = "break"   // focus block done; 5-min break running
	PomodoroDone    PomodoroPhase = "done"     // all blocks finished
)

// PomodoroSession represents an active pomodoro work session.
// TotalPomodoros = floor(requestedMinutes / pomodoroDuration).
type PomodoroSession struct {
	ID              int64         `json:"id"`
	UserID          int64         `json:"user_id"`
	TotalPomodoros  int           `json:"total_pomodoros"`
	CurrentPomodoro int           `json:"current_pomodoro"` // 1-based index of the currently active pomodoro
	Phase           PomodoroPhase `json:"phase"`            // focus | break | done
	PhaseStartedAt  time.Time     `json:"phase_started_at"` // when the current phase began
	ChatID          int64         `json:"chat_id"`          // Telegram chat to send messages to
	MessageID       int           `json:"message_id"`       // message_id of last bot message (for reference)
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}
