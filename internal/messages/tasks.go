package messages

import "fmt"

// TaskReminder returns the due-time reminder text for a task.
func TaskReminder(title string, points int) string {
	return fmt.Sprintf("⏰ *Task reminder*\n\n%s\n_%d pts_", title, points)
}

// DailyReminder returns the morning summary message.
// pendingCount = 0 means a clean slate message is returned.
func DailyReminder(name string, pendingCount int) string {
	if pendingCount == 0 {
		return fmt.Sprintf(
			"☀️ *Good morning, %s!*\n\nYou have no pending tasks today. Great job keeping up! 🎉",
			name,
		)
	}
	return fmt.Sprintf(
		"⏰ *Good morning, %s!*\n\nYou have *%d* pending task(s). Let's get moving! 💪\n\nUse /tasks to view them.",
		name, pendingCount,
	)
}
