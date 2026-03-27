package messages

import "fmt"

// Welcome returns the multi-line welcome message for /start.
// name should already be escaped for MarkdownV2 by the caller.
func Welcome(name string) string {
	return fmt.Sprintf(
		"👋 Welcome, *%s*\\!\n\n"+
			"I'm your *Discipline Bot* — track habits, complete tasks, and earn points\\.\n\n"+
			"*Commands:*\n"+
			"/tasks — view your pending tasks\n"+
			"/status — your points & streak\n"+
			"/done `<id>` — mark a task complete\n"+
			"/report — weekly summary",
		name,
	)
}
