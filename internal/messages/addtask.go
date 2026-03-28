package messages

import "fmt"

func AddTaskUsage(errMsg string) string {
	help := "Uso: /addtask <puntos> [recurrencia] [fecha] [HH:MM] <título>\n\n" +
		"Ejemplos:\n" +
		"  /addtask 10 Meditación\n" +
		"  /addtask 10 daily Meditación\n" +
		"  /addtask 10 daily 08:00 Tomar medicamento\n" +
		"  /addtask 10 tomorrow 09:00 Dentista\n" +
		"  /addtask 10 +3 Repasar apuntes\n" +
		"  /addtask 10 2026-03-20 09:00 Llamar al banco\n\n" +
		"Fechas: tomorrow · +N · YYYY-MM-DD\n" +
		"Recurrencias: daily · weekly · biweekly · monthly"
	return "❌ " + errMsg + "\n\n" + help
}

func AddTaskCancelledEdit(rawArgs string) string  { return fmt.Sprintf(loc.Addtask.CancelledEdit, rawArgs) }
func AddTaskCreatedHeader(id int64) string         { return fmt.Sprintf(loc.Addtask.CreatedHeader, id) }

func AddTaskRecurrenceLabel(recurrence string) (string, bool) {
	labels := map[string]string{
		"daily":    loc.Addtask.RecurrenceDaily,
		"weekly":   loc.Addtask.RecurrenceWeekly,
		"biweekly": loc.Addtask.RecurrenceBiweekly,
		"monthly":  loc.Addtask.RecurrenceMonthly,
	}
	label, ok := labels[recurrence]
	return label, ok
}

func AddTaskErrRead() string       { return loc.Addtask.ErrRead }
func AddTaskErrParse() string      { return loc.Addtask.ErrParse }
func AddTaskConfirm() string       { return loc.Addtask.Confirm }
func AddTaskCancelled() string     { return loc.Addtask.Cancelled }
func AddTaskPreviewHeader() string { return loc.Addtask.PreviewHeader }
