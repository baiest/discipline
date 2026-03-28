package messages

import "fmt"

func HydrationReminder(current, goal int) string {
	return fmt.Sprintf(loc.Hydration.Reminder, current, goal)
}
