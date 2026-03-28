package domain

import "time"

// NotificationEventType identifies the kind of real-time event.
type NotificationEventType string

const (
	EventTaskReminder     NotificationEventType = "task_reminder"
	EventNag              NotificationEventType = "nag"
	EventTaskOverdue      NotificationEventType = "task_overdue"
	EventHydrationReminder NotificationEventType = "hydration_reminder"
	EventExerciseReminder NotificationEventType = "exercise_reminder"
	EventExerciseComplete NotificationEventType = "exercise_complete"
	EventReadingReminder  NotificationEventType = "reading_reminder"
	EventReadingComplete  NotificationEventType = "reading_complete"
	EventPomodoroPhase    NotificationEventType = "pomodoro_phase"
	EventPointsUpdate     NotificationEventType = "points_update"
	EventDailyReminder    NotificationEventType = "daily_reminder"
	EventDailyReset       NotificationEventType = "daily_reset"
	EventGoodMorning      NotificationEventType = "good_morning"
	EventGoodNight        NotificationEventType = "good_night"
)

// NotificationEvent is a queued event destined for real-time delivery.
type NotificationEvent struct {
	ID        int64
	UserID    int64
	EventType NotificationEventType
	Payload   string // JSON
	CreatedAt time.Time
}
