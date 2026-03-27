package messages

// DeltaskUsage returns the usage string for /deltask.
func DeltaskUsage() string {
	return "Usage: /deltask <position> — use the number from /tasks"
}

// DeltaskDeleted returns the success message after a task is deleted.
func DeltaskDeleted() string {
	return "🗑️ Task deleted."
}

// DeltaskErrCouldNotDelete returns the error message when a task cannot be deleted.
func DeltaskErrCouldNotDelete() string {
	return ErrCouldNotDelete
}
