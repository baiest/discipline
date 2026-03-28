package messages

import "fmt"

func ReadingReminder(durationMinutes int) string {
	return fmt.Sprintf(loc.Reading.Reminder, durationMinutes)
}

func ReadingComplete(durationMinutes, points int) string {
	return fmt.Sprintf(loc.Reading.Complete, durationMinutes, points)
}
