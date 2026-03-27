package messages

// TasksEmpty returns the message when there are no pending tasks.
func TasksEmpty() string {
	return "✅ No pending tasks! Great work."
}

// TasksHeader returns the header line for the pending tasks list.
func TasksHeader() string {
	return "📋 *Pending Tasks:*\n\n"
}

// TasksFooter returns the footer hint shown below the pending tasks list.
func TasksFooter() string {
	return "\n_Complete a task: /tasks done <pos> · View completed: /tasks undo_"
}

// TasksNoRecent returns the message when there are no recently completed tasks.
func TasksNoRecent() string {
	return "No tasks completed in the last 3 days."
}

// TasksRecentHeader returns the header for the recently-completed tasks list.
func TasksRecentHeader() string {
	return "↩️ *Recently Completed*\n\n"
}

// TasksInvalidPosition returns the error for an invalid /tasks done position.
func TasksInvalidPosition() string {
	return "❌ Invalid position — use the number shown in /tasks"
}
