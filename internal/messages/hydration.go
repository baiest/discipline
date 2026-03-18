package messages

import "fmt"

// HydrationReminder returns the reminder text shown when the user should drink
// their next glass of water. current is the 1-based glass number.
func HydrationReminder(current, goal int) string {
	return fmt.Sprintf("💧 *Hydration reminder*\n\nGlass %d/%d", current, goal)
}
