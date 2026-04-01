package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/messages"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

type statusCommand struct {
	sender    telegram.Sender
	users     services.UserService
	tasks     services.TaskService
	hydration services.HydrationService
	exercise  services.ExerciseService
	pomodoro  services.PomodoroService
	reports   services.ReportService
	tags      services.TagService
	loc       *time.Location
}

// NewStatusCommand creates the /status command handler.
func NewStatusCommand(
	sender telegram.Sender,
	users services.UserService,
	tasks services.TaskService,
	hydration services.HydrationService,
	exercise services.ExerciseService,
	pomodoro services.PomodoroService,
	reports services.ReportService,
	tags services.TagService,
	loc *time.Location,
) Command {
	if loc == nil {
		loc = time.UTC
	}
	return &statusCommand{
		sender:    sender,
		users:     users,
		tasks:     tasks,
		hydration: hydration,
		exercise:  exercise,
		pomodoro:  pomodoro,
		reports:   reports,
		tags:      tags,
		loc:       loc,
	}
}

func (c *statusCommand) Name() string { return "status" }

func (c *statusCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
	msg := update.Message
	user, err := c.users.GetOrCreate(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		return err
	}

	pending, err := c.tasks.ListPendingTasks(ctx, user.ID)
	if err != nil {
		return err
	}

	// Today's points: sum of progress entries since local midnight.
	now := time.Now().In(c.loc)
	todayMidnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, c.loc).UTC()
	todayPoints, _ := c.reports.GetDailyPoints(ctx, user.ID, todayMidnight)

	var sb strings.Builder
	sb.WriteString(messages.StatusHeader(now.Format("Mon, 02 Jan")))
	sb.WriteString(messages.StatusPoints(todayPoints, user.Points))
	sb.WriteString(messages.StatusStreak(user.Streak))
	sb.WriteString(messages.StatusPendingTasks(len(pending)))

	// Hydration status.
	if h, err := c.hydration.GetHabit(ctx, user.ID); err == nil && h != nil {
		sb.WriteString("\n")
		today := now.Format("2006-01-02")
		if h.LastResetDate != today {
			h.CurrentCount = 0
		}
		if h.NextRemindAt != nil && h.NextRemindAt.After(time.Now().UTC()) {
			remaining := time.Until(*h.NextRemindAt).Round(time.Minute)
			sb.WriteString(messages.StatusWaterWithNext(h.CurrentCount, h.DailyGoal, formatDuration(remaining)))
		} else {
			sb.WriteString(messages.StatusWater(h.CurrentCount, h.DailyGoal))
		}
	}

	// Exercise status — one line per enabled session.
	if sessions, err := c.exercise.ListSessions(ctx, user.ID); err == nil {
		today := now.Format("2006-01-02")
		for _, e := range sessions {
			if !e.Enabled {
				continue
			}
			sb.WriteString("\n")
			switch {
			case e.ExerciseStartedAt != nil:
				deadline := e.ExerciseStartedAt.Add(time.Duration(e.DurationMinutes) * time.Minute)
				remaining := time.Until(deadline).Round(time.Minute)
				if remaining > 0 {
					sb.WriteString(messages.StatusExerciseInProgress(e.Name, formatDuration(remaining)))
				} else {
					sb.WriteString(messages.StatusExerciseCompleting(e.Name))
				}
			case e.LastCompletedAt != nil && e.LastCompletedAt.In(c.loc).Format("2006-01-02") == today:
				sb.WriteString(messages.StatusExerciseDone(e.Name, e.ExerciseTime, e.DurationMinutes))
			default:
				sb.WriteString(messages.StatusExercisePending(e.Name, e.ExerciseTime, e.DurationMinutes))
			}
		}
	}

	// Pomodoro status.
	if session, err := c.pomodoro.FindActiveSession(ctx, user.ID); err == nil && session != nil {
		sb.WriteString("\n")
		elapsed := time.Since(session.PhaseStartedAt).Round(time.Minute)
		sb.WriteString(messages.StatusPomodoro(session.CurrentPomodoro, session.TotalPomodoros,
			string(session.Phase), formatDuration(elapsed)))
	}

	// Tag statistics.
	if tagCounts, err := c.tags.CountTasksByTag(ctx, user.ID); err == nil && len(tagCounts) > 0 {
		sb.WriteString("\n\n*📋 Tag Statistics*:\n")
		for tagName, count := range tagCounts {
			sb.WriteString(fmt.Sprintf("• `%s` — %d pending\n", escapeMD(tagName), count))
		}
	}

	reply := tgbotapi.NewMessage(msg.Chat.ID, sb.String())
	reply.ParseMode = tgbotapi.ModeMarkdown
	return c.sender.Send(ctx, reply)
}

// formatDuration formats a duration as "Xh Ym" or "Ym".
func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}
