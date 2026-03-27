package messages

// Shared error strings used across multiple commands.
const (
	ErrInvalidTaskID    = "❌ Invalid task ID."
	ErrCouldNotComplete = "❌ Could not complete task. Check the ID and try again."
	ErrCouldNotDelete   = "❌ Could not delete task. Check the ID and try again."
	ErrGeneric          = "⚠️ Something went wrong. Please try again."
)
