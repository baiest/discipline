package messages

import "fmt"

// AddTaskUsage returns the multi-line /addtask usage help string.
func AddTaskUsage(errMsg string) string {
	help := "Uso: /addtask <puntos> [recurrencia] [fecha] [HH:MM] <título>\n\n" +
		"Ejemplos:\n" +
		"  /addtask 10 Meditation\n" +
		"  /addtask 10 daily Meditation\n" +
		"  /addtask 10 daily 08:00 Take medication\n" +
		"  /addtask 10 tomorrow 09:00 Dentist\n" +
		"  /addtask 10 +3 Review notes\n" +
		"  /addtask 10 2026-03-20 09:00 Call bank\n\n" +
		"Fechas: tomorrow · +N · YYYY-MM-DD\n" +
		"Recurrencias: daily · weekly · biweekly · monthly"
	return "❌ " + errMsg + "\n\n" + help
}

// AddTaskCancelledEdit returns the text shown when a user cancels a task creation.
func AddTaskCancelledEdit(rawArgs string) string {
	return "❌ Cancelado. Edita y reenvía:\n/addtask " + rawArgs
}

// AddTaskCreated returns the success message after a task is created.
// Uses fmt.Sprintf internally and is called from formatCreated.
// Kept as a helper in commands/addtask.go; no duplicate extraction needed.

// Toasts (short callback answer strings).
const (
	AddTaskErrRead   = "❌ No se pudo leer la tarea"
	AddTaskErrParse  = "❌ Error al parsear la tarea"
	AddTaskConfirm   = "✅ Tarea creada"
	AddTaskCancelled = "Cancelado"
)

// AddTaskPreviewHeader is the first line of the preview message.
const AddTaskPreviewHeader = "📋 Nueva tarea:"

// AddTaskRecurrenceLabel returns the display label for a recurrence value.
func AddTaskRecurrenceLabel(recurrence string) (string, bool) {
	labels := map[string]string{
		"daily":    "🔁 Daily",
		"weekly":   "🔁 Weekly",
		"biweekly": "🔁 Every 2 weeks",
		"monthly":  "🔁 Monthly",
	}
	label, ok := labels[recurrence]
	return label, ok
}

// AddTaskCreatedHeader returns the first line of the "task created" confirmation message.
func AddTaskCreatedHeader(id int64) string {
	return fmt.Sprintf("✅ Task created! [%d]", id)
}
