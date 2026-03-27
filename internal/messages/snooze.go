package messages

// FailAcknowledged returns the message sent after a task is marked as failed.
func FailAcknowledged() string {
	return "Noted. This task has been marked as failed and won't bother you again."
}

// Toasts for the fail callback.
const (
	FailErrCouldNot = "❌ Could not mark task as failed."
	FailToast       = "❌ Task marked as failed."
)
