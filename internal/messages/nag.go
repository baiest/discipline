package messages

import (
	"fmt"
	"math/rand"
)

func RandomScolding(level int, name, task string) string {
	var pool []string
	switch level {
	case 0:
		pool = loc.Nag.Gentle
	case 1:
		pool = loc.Nag.Pressure
	case 2:
		pool = loc.Nag.Aggressive
	default:
		pool = loc.Nag.Savage
	}
	return fmt.Sprintf(pool[rand.Intn(len(pool))], name, task)
}

func NagLevel(nagCount, maxNagCount int) int {
	if maxNagCount == 0 {
		return 0
	}
	ratio := float64(nagCount) / float64(maxNagCount)
	switch {
	case ratio < 0.25:
		return 0
	case ratio < 0.50:
		return 1
	case ratio < 0.75:
		return 2
	default:
		return 3
	}
}

func TaskOverdue(name, title string) string {
	tpl := loc.Nag.Overdue[rand.Intn(len(loc.Nag.Overdue))]
	return fmt.Sprintf(tpl, name, title)
}

// RecurringMorningNag returns a morning reminder message for a recurring task
// that was not completed the previous day.
func RecurringMorningNag(name, title string) string {
	tpl := loc.Nag.MorningNag[rand.Intn(len(loc.Nag.MorningNag))]
	return fmt.Sprintf(tpl, name, title)
}
