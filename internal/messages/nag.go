package messages

import (
	"fmt"
	"math/rand"
)

var gentle = []string{
	"Hey %s, remember to do this: *%s* 🙂",
	"Quick reminder %s: *%s*",
	"%s, don't forget this task: *%s*",
}

var pressure = []string{
	"%s... you said you'd do *%s*. What happened?",
	"%s, still not done? *%s* is waiting.",
	"%s, procrastination detected. Task: *%s*",
}

var aggressive = []string{
	"%s stop procrastinating and finish *%s* 😤",
	"%s, you are ignoring *%s* again.",
	"%s, this task won't disappear: *%s*",
}

var savage = []string{
	"%s this is embarrassing. *%s* is still undone.",
	"%s, your future self is disappointed. Do *%s*.",
	"%s, you've ignored this task too long: *%s*",
}

// RandomScolding returns a random nag message at the given severity level.
// level 0 = gentle, 1 = pressure, 2 = aggressive, 3+ = savage.
func RandomScolding(level int, name, task string) string {
	var pool []string
	switch level {
	case 0:
		pool = gentle
	case 1:
		pool = pressure
	case 2:
		pool = aggressive
	default:
		pool = savage
	}
	return fmt.Sprintf(pool[rand.Intn(len(pool))], name, task)
}

// NagLevel maps the current nag count to a severity level (0–3).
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

// TaskOverdue returns the message sent when a task has been nagged the maximum
// number of times and is now marked as overdue.
func TaskOverdue(name, title string) string {
	return fmt.Sprintf(
		"🚨 *Hey, %s!*\n\nYou ignored this task too many times. It is now marked as *Overdue*:\n\n_%s_",
		name, title,
	)
}
