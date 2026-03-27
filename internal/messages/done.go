package messages

import "fmt"

// DoneCompleted returns the success message when a task is completed.
func DoneCompleted(title string, points int) string {
	return fmt.Sprintf("✅ %s completed! +%d pts 🎉", title, points)
}

// DoneUndone returns the message when a task is moved back to pending.
func DoneUndone(title string, points int) string {
	return fmt.Sprintf("↩️ %s moved back to pending. -%d pts", title, points)
}

// DoneUndoExpired returns the message when the undo window has expired.
func DoneUndoExpired(minutes int) string {
	return fmt.Sprintf("⏰ %d-minute undo window expired", minutes)
}

// DoneUsage returns the usage string for the /done command.
func DoneUsage() string {
	return "Usage: /done <position> — use the number from /tasks"
}

// Toasts and short error strings for done callbacks.
const (
	DoneTaskDone        = "✅ Task done!"
	DoneUndoneToast     = "↩️ Undone"
	DoneCancelled       = "❌ Cancelled."
	DoneCancelledToast  = "Cancelled"
	DoneErrNotFound     = "❌ Task not found or already done"
	DoneErrCouldNotUndo = "❌ Could not undo"
	DoneErrNotYours     = "❌ Not your task"
	DoneErrTaskNotFound = "❌ Task not found"
	DoneErrInvalidID    = "❌ Invalid task ID"
	DoneErrCouldNotComplete = "❌ Could not complete task"
)
