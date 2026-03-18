package messages

import "fmt"

// ExerciseReminder returns the message sent at the user's scheduled exercise time.
func ExerciseReminder(durationMinutes int) string {
	return fmt.Sprintf("🏃 *Exercise time*\n\n%d minute workout", durationMinutes)
}

// ExerciseComplete returns the message sent when the exercise session timer elapses.
// Uses MarkdownV2 escaping — callers must set ParseMode = ModeMarkdownV2.
func ExerciseComplete(durationMinutes, points int) string {
	return fmt.Sprintf(
		"🎉 *Workout completed\\!*\n\n%d minutes done\\. \\+%d points\\!",
		durationMinutes, points,
	)
}
