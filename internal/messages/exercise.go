package messages

import "fmt"

func ExerciseReminder(durationMinutes int) string {
	return fmt.Sprintf(loc.Exercise.Reminder, durationMinutes)
}

func ExerciseComplete(durationMinutes, points int) string {
	return fmt.Sprintf(loc.Exercise.Complete, durationMinutes, points)
}
