package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// addTaskCommand handles /addtask.
//
// Format:
//
//	/addtask <points> [daily|weekly|biweekly|monthly] [date] [HH:MM] <title...>
//
// Date forms: tomorrow · +N (days) · YYYY-MM-DD
//
// Examples:
//
//	/addtask 10 Meditation
//	/addtask 10 daily Meditation
//	/addtask 10 daily 08:00 Take medication
//	/addtask 10 tomorrow Dentist
//	/addtask 10 tomorrow 09:00 Dentist
//	/addtask 10 +3 Review notes
//	/addtask 10 2026-03-20 09:00 Call bank
//	/addtask 20 weekly 09:00 Weekly review
type addTaskCommand struct {
	sender          telegram.Sender
	users           services.UserService
	tasks           services.TaskService
	tags            services.TagService
	loc             *time.Location // configured app timezone
	reminderHour    int
	reminderMinute  int
}

// NewAddTaskCommand creates the /addtask command handler.
// loc is the application timezone (from TIMEZONE env var); pass time.UTC if unset.
// reminderHour and reminderMinute are used as the default due time when a
// recurring task is created without an explicit time.
func NewAddTaskCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService, tags services.TagService, loc *time.Location, reminderHour, reminderMinute int) Command {
	if loc == nil {
		loc = time.UTC
	}
	return &addTaskCommand{sender: sender, users: users, tasks: tasks, tags: tags, loc: loc, reminderHour: reminderHour, reminderMinute: reminderMinute}
}

func (c *addTaskCommand) Name() string { return "addtask" }

func (c *addTaskCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	chatID := msg.Chat.ID
	rawArgs := msg.CommandArguments()

	input, err := parseAddTask(rawArgs, c.loc, c.reminderHour, c.reminderMinute)
	if err != nil {
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, messages.AddTaskUsage(err.Error())))
	}

	preview := formatPreview(input, rawArgs, c.loc)
	reply := tgbotapi.NewMessage(chatID, preview)
	reply.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(messages.BtnConfirmTask(), "confirm_task:"),
			tgbotapi.NewInlineKeyboardButtonData(messages.BtnCancelTask(), "cancel_task:"),
		),
	)
	return c.sender.Send(ctx, reply)
}

// NewConfirmTaskHandler returns the callback handler for "confirm_task:".
// It reads the original args from the "#args:" line embedded in the preview
// message, re-parses them, and creates the task — no in-memory state needed.
func NewConfirmTaskHandler(sender telegram.Sender, users services.UserService, tasks services.TaskService, tags services.TagService, loc *time.Location, reminderHour, reminderMinute int) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID
		msgID := cb.Message.MessageID

		rawArgs, ok := extractArgs(cb.Message.Text)
		if !ok {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.AddTaskErrRead())
			return nil
		}

		input, err := parseAddTask(rawArgs, loc, reminderHour, reminderMinute)
		if err != nil {
			_ = sender.AnswerCallback(ctx, cb.ID, messages.AddTaskErrParse())
			return nil
		}

		user, err := users.GetOrCreate(ctx, cb.From.ID, cb.From.UserName, cb.From.FirstName)
		if err != nil {
			return err
		}
		input.UserID = user.ID

		task, err := tasks.CreateTask(ctx, *input)
		if err != nil {
			return err
		}

		// Set tags if any were provided
		if len(input.Tags) > 0 {
			if err := tags.SetTagsOnTask(ctx, user.ID, task.ID, input.Tags); err != nil {
				return fmt.Errorf("set task tags: %w", err)
			}
			// Reload task to populate tags field
			task, err = tasks.FindByID(ctx, task.ID)
			if err != nil {
				return err
			}
		}

		// Replace preview with success message (removes the inline buttons).
		edited := tgbotapi.NewEditMessageText(chatID, msgID, formatCreated(task, loc))
		if err := sender.Send(ctx, edited); err != nil {
			return err
		}
		return sender.AnswerCallback(ctx, cb.ID, messages.AddTaskConfirm())
	}
}

// NewCancelTaskHandler returns the callback handler for "cancel_task:".
// It edits the preview message to show the original command so the user
// can copy-paste, fix it, and resend.
func NewCancelTaskHandler(sender telegram.Sender) telegram.Handler {
	return func(ctx context.Context, update tgbotapi.Update) error {
		cb := update.CallbackQuery
		chatID := cb.Message.Chat.ID
		msgID := cb.Message.MessageID

		rawArgs, _ := extractArgs(cb.Message.Text)
		edited := tgbotapi.NewEditMessageText(chatID, msgID, messages.AddTaskCancelledEdit(rawArgs))
		if err := sender.Send(ctx, edited); err != nil {
			return err
		}
		return sender.AnswerCallback(ctx, cb.ID, messages.AddTaskCancelled())
	}
}

// extractArgs finds the "#args:" line in a preview message and returns the
// raw command arguments embedded there by Execute.
func extractArgs(text string) (string, bool) {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "#args:") {
			return strings.TrimPrefix(line, "#args:"), true
		}
	}
	return "", false
}

// parseAddTask parses command arguments into a CreateTaskInput.
// Grammar: <points> [recurrence] [date] [HH:MM] <title words...>
// When a recurrence is given but no explicit time, dueAt defaults to today at
// reminderHour:reminderMinute (tomorrow if that time has already passed).
func parseAddTask(args string, loc *time.Location, reminderHour, reminderMinute int) (*services.CreateTaskInput, error) {
	tokens := strings.Fields(args)
	if len(tokens) < 2 {
		return nil, fmt.Errorf("not enough arguments")
	}

	idx := 0

	// 1. Points — must be the first token.
	points, err := strconv.Atoi(tokens[idx])
	if err != nil || points < 1 {
		return nil, fmt.Errorf("first argument must be a positive number of points")
	}
	idx++

	// 2. Optional recurrence keyword.
	var recurrence domain.Recurrence
	if idx < len(tokens) {
		if r, ok := parseRecurrence(tokens[idx]); ok {
			recurrence = r
			idx++
		}
	}

	// 3. Optional date: "tomorrow", "+N", or "YYYY-MM-DD".
	var baseDate time.Time // zero means "use today" in parseTimeOnDate
	if idx < len(tokens) {
		if d, ok := parseDate(tokens[idx], loc); ok {
			baseDate = d
			idx++
		}
	}

	// 4. Optional time HH:MM, anchored to baseDate (or today if baseDate is zero).
	var dueAt *time.Time
	if idx < len(tokens) {
		if t, ok := parseTimeOnDate(tokens[idx], baseDate, loc); ok {
			dueAt = &t
			idx++
		} else if !baseDate.IsZero() {
			// Date given but next token is not a time — use start of that day.
			t := baseDate.UTC()
			dueAt = &t
		}
	} else if !baseDate.IsZero() {
		// Date given but no more tokens — use start of that day (title will be
		// missing and caught by the check below).
		t := baseDate.UTC()
		dueAt = &t
	}

	// 5. Everything remaining is the title and optional tags (tokens starting with #).
	if idx >= len(tokens) {
		return nil, fmt.Errorf("title is required")
	}

	// Extract tags (tokens starting with #) and title (everything else).
	var titleTokens []string
	var tags []string
	for _, token := range tokens[idx:] {
		if strings.HasPrefix(token, "#") {
			// Remove the # and add to tags
			tagName := strings.TrimPrefix(token, "#")
			if tagName != "" { // ignore bare #
				tags = append(tags, strings.ToLower(tagName))
			}
		} else {
			titleTokens = append(titleTokens, token)
		}
	}

	if len(titleTokens) == 0 {
		return nil, fmt.Errorf("title is required")
	}
	title := strings.Join(titleTokens, " ")

	// When a recurrence is set but no explicit time was given, default to the
	// configured reminder time so the task doesn't silently land at 00:00.
	if dueAt == nil && recurrence != domain.RecurrenceNone {
		now := time.Now().In(loc)
		t := time.Date(now.Year(), now.Month(), now.Day(), reminderHour, reminderMinute, 0, 0, loc)
		if !t.After(now) {
			t = t.AddDate(0, 0, 1)
		}
		utc := t.UTC()
		dueAt = &utc
	}

	return &services.CreateTaskInput{
		Title:      title,
		Points:     points,
		Recurrence: recurrence,
		DueAt:      dueAt,
		Tags:       tags,
	}, nil
}

var recurrenceMap = map[string]domain.Recurrence{
	"daily":    domain.RecurrenceDaily,
	"weekly":   domain.RecurrenceWeekly,
	"biweekly": domain.RecurrenceBiweekly,
	"monthly":  domain.RecurrenceMonthly,
}

func parseRecurrence(s string) (domain.Recurrence, bool) {
	r, ok := recurrenceMap[strings.ToLower(s)]
	return r, ok
}

// parseDate parses optional date tokens: "tomorrow", "+N" (days), "YYYY-MM-DD".
// The returned time is midnight of the target day in loc.
func parseDate(s string, loc *time.Location) (time.Time, bool) {
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	switch strings.ToLower(s) {
	case "tomorrow":
		return today.AddDate(0, 0, 1), true
	}
	if strings.HasPrefix(s, "+") {
		n, err := strconv.Atoi(s[1:])
		if err == nil && n > 0 {
			return today.AddDate(0, 0, n), true
		}
	}
	// YYYY-MM-DD
	if t, err := time.ParseInLocation("2006-01-02", s, loc); err == nil {
		return t, true
	}
	return time.Time{}, false
}

// parseTimeOnDate parses "HH:MM" anchored to base. If base is zero, uses today.
// Only auto-advances to the next day when no explicit date was given and the
// time has already passed.
func parseTimeOnDate(s string, base time.Time, loc *time.Location) (time.Time, bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return time.Time{}, false
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return time.Time{}, false
	}

	var anchor time.Time
	if base.IsZero() {
		now := time.Now().In(loc)
		anchor = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	} else {
		b := base.In(loc)
		anchor = time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, loc)
	}

	t := time.Date(anchor.Year(), anchor.Month(), anchor.Day(), h, m, 0, 0, loc)
	// Auto-advance to tomorrow only when no explicit date was provided and the
	// time has already passed today.
	if base.IsZero() && t.Before(time.Now().In(loc)) {
		t = t.AddDate(0, 0, 1)
	}
	return t.UTC(), true
}

func formatPreview(input *services.CreateTaskInput, rawArgs string, loc *time.Location) string {
	lines := []string{
		messages.AddTaskPreviewHeader(),
		fmt.Sprintf("📝 %s", input.Title),
		fmt.Sprintf("🏆 %d pts", input.Points),
	}
	if label, ok := messages.AddTaskRecurrenceLabel(string(input.Recurrence)); ok {
		lines = append(lines, label)
	}
	if input.DueAt != nil {
		lines = append(lines, fmt.Sprintf("⏰ %s", formatDueDate(*input.DueAt, loc)))
	}
	if len(input.Tags) > 0 {
		lines = append(lines, fmt.Sprintf("🏷️ %s", strings.Join(input.Tags, ", ")))
	}
	// Hidden args line — read back by confirm/cancel handlers.
	lines = append(lines, "#args:"+rawArgs)
	return strings.Join(lines, "\n")
}

// formatDueDate formats a UTC timestamp as a human-readable local date/time.
// Shows "Hoy" / "Mañana" for today and tomorrow. Omits time when it is midnight.
func formatDueDate(t time.Time, loc *time.Location) string {
	local := t.In(loc)
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	tomorrow := today.AddDate(0, 0, 1)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)

	var dateStr string
	switch {
	case day.Equal(today):
		dateStr = "Hoy"
	case day.Equal(tomorrow):
		dateStr = "Mañana"
	default:
		dateStr = local.Format("Mon 02 Jan")
	}

	if local.Hour() == 0 && local.Minute() == 0 {
		return dateStr
	}
	return fmt.Sprintf("%s, %s", dateStr, local.Format("15:04"))
}

func formatCreated(t *domain.Task, loc *time.Location) string {
	lines := []string{
		messages.AddTaskCreatedHeader(t.ID),
		fmt.Sprintf("📝 %s", t.Title),
		fmt.Sprintf("🏆 %d pts", t.Points),
	}
	if label, ok := messages.AddTaskRecurrenceLabel(string(t.Recurrence)); ok {
		lines = append(lines, label)
	}
	if t.DueAt != nil {
		lines = append(lines, fmt.Sprintf("⏰ Due: %s", t.DueAt.In(loc).Format("Mon 02 Jan 15:04")))
	}
	return strings.Join(lines, "\n")
}
