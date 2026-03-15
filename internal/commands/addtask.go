package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// addTaskCommand handles /addtask.
//
// Format:
//
//	/addtask <points> [daily|weekly|biweekly|monthly] [HH:MM] <title...>
//
// Examples:
//
//	/addtask 10 Meditation
//	/addtask 10 daily Meditation
//	/addtask 10 daily 08:00 Take medication
//	/addtask 20 weekly 09:00 Weekly review
//	/addtask 5 monthly Pay bills
//	/addtask 15 biweekly 10:00 Biweekly meeting
type addTaskCommand struct {
	sender telegram.Sender
	users  services.UserService
	tasks  services.TaskService
	loc    *time.Location // configured app timezone for parsing "HH:MM" due times
}

// NewAddTaskCommand creates the /addtask command handler.
// loc is the application timezone (from TIMEZONE env var); pass time.UTC if unset.
func NewAddTaskCommand(sender telegram.Sender, users services.UserService, tasks services.TaskService, loc *time.Location) Command {
	if loc == nil {
		loc = time.UTC
	}
	return &addTaskCommand{sender: sender, users: users, tasks: tasks, loc: loc}
}

func (c *addTaskCommand) Name() string { return "addtask" }

func (c *addTaskCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	chatID := msg.Chat.ID

	input, err := parseAddTask(msg.CommandArguments(), c.loc)
	if err != nil {
		help := "Usage: /addtask <points> [recurrence] [HH:MM] <title>\n\n" +
			"Examples:\n" +
			"  /addtask 10 Meditation\n" +
			"  /addtask 10 daily Meditation\n" +
			"  /addtask 10 daily 08:00 Take medication\n" +
			"  /addtask 20 weekly 09:00 Weekly review\n" +
			"  /addtask 5 monthly Pay bills\n" +
			"  /addtask 15 biweekly 10:00 Biweekly meeting\n\n" +
			"Recurrences: daily · weekly · biweekly · monthly"
		return c.sender.Send(ctx, tgbotapi.NewMessage(chatID, "❌ "+err.Error()+"\n\n"+help))
	}

	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	input.UserID = user.ID
	task, err := c.tasks.CreateTask(ctx, *input)
	if err != nil {
		return err
	}

	reply := tgbotapi.NewMessage(chatID, formatCreated(task, c.loc))
	return c.sender.Send(ctx, reply)
}

// parseAddTask parses command arguments into a CreateTaskInput.
// Grammar: <points> [recurrence] [HH:MM] <title words...>
func parseAddTask(args string, loc *time.Location) (*services.CreateTaskInput, error) {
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

	// 3. Optional time HH:MM.
	var dueAt *time.Time
	if idx < len(tokens) {
		if t, ok := parseTime(tokens[idx], loc); ok {
			dueAt = &t
			idx++
		}
	}

	// 4. Everything remaining is the title.
	if idx >= len(tokens) {
		return nil, fmt.Errorf("title is required")
	}
	title := strings.Join(tokens[idx:], " ")

	return &services.CreateTaskInput{
		Title:      title,
		Points:     points,
		Recurrence: recurrence,
		DueAt:      dueAt,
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

// parseTime parses "HH:MM" and returns a time.Time set to today at that hour
// in the given timezone. Returns false if the string doesn't match.
func parseTime(s string, loc *time.Location) (time.Time, bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return time.Time{}, false
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return time.Time{}, false
	}
	now := time.Now().In(loc)
	t := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, loc)
	// If the time has already passed today, schedule for tomorrow.
	if t.Before(time.Now()) {
		t = t.AddDate(0, 0, 1)
	}
	// Normalize to UTC so SQLite string comparisons are always consistent.
	return t.UTC(), true
}

func formatCreated(t *domain.Task, loc *time.Location) string {
	recurrenceLabel := map[domain.Recurrence]string{
		domain.RecurrenceDaily:    "🔁 Daily",
		domain.RecurrenceWeekly:   "🔁 Weekly",
		domain.RecurrenceBiweekly: "🔁 Every 2 weeks",
		domain.RecurrenceMonthly:  "🔁 Monthly",
	}

	lines := []string{
		fmt.Sprintf("✅ Task created! [%d]", t.ID),
		fmt.Sprintf("📝 %s", t.Title),
		fmt.Sprintf("🏆 %d pts", t.Points),
	}
	if label, ok := recurrenceLabel[t.Recurrence]; ok {
		lines = append(lines, label)
	}
	if t.DueAt != nil {
		lines = append(lines, fmt.Sprintf("⏰ Due: %s", t.DueAt.In(loc).Format("Mon 02 Jan 15:04")))
	}
	return strings.Join(lines, "\n")
}
