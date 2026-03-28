package messages

import "fmt"

// TaskReminder returns a task reminder message.
func TaskReminder(title string) string {
	return fmt.Sprintf(loc.Tasks.Reminder, title)
}

// DailyReminder is an alias for GoodMorning — kept for call-site compatibility.
func DailyReminder(name string, pendingCount int) string {
	return GoodMorning(name, pendingCount)
}
