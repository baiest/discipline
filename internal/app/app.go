package app

import (
	"context"
	"fmt"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/robfig/cron/v3"

	"github.com/baiest/discipline/internal/commands"
	"github.com/baiest/discipline/internal/config"
	sqliterepo "github.com/baiest/discipline/internal/repository/sqlite"
	"github.com/baiest/discipline/internal/scheduler"
	"github.com/baiest/discipline/internal/scheduler/jobs"
	"github.com/baiest/discipline/internal/services"
	"github.com/baiest/discipline/internal/telegram"
)

// App holds the fully-wired application graph.
type App struct {
	bot   *telegram.Bot
	sched *scheduler.Scheduler
}

// New assembles all dependencies via constructor injection and returns a
// ready-to-run App. No global state is used.
func New(cfg *config.Config) (*App, error) {
	// ── Database ──────────────────────────────────────────────────────────────
	db, err := sqliterepo.Open(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	log.Println("app: database connected")

	// ── Repositories ──────────────────────────────────────────────────────────
	userRepo := sqliterepo.NewUserRepository(db)
	// loc is loaded below with the scheduler; we need it here too so the
	// repository and addtask command compute day boundaries in the right zone.
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		return nil, fmt.Errorf("load timezone %q: %w", cfg.Timezone, err)
	}

	taskRepo := sqliterepo.NewTaskRepository(db, loc)
	progRepo := sqliterepo.NewProgressRepository(db)

	// ── Services ──────────────────────────────────────────────────────────────
	userSvc := services.NewUserService(userRepo)
	taskSvc := services.NewTaskService(taskRepo, progRepo, userRepo)
	pointsSvc := services.NewPointsService(userRepo, progRepo)
	reportSvc := services.NewReportService(userRepo, taskRepo, progRepo)

	// ── Telegram bot ──────────────────────────────────────────────────────────
	bot, err := telegram.New(cfg.TelegramToken, cfg.Debug)
	if err != nil {
		return nil, fmt.Errorf("init telegram: %w", err)
	}
	// H1 fix: reject updates from users not in the allowlist.
	if len(cfg.AllowedUserIDs) == 0 {
		log.Println("WARNING: ALLOWED_USER_IDS is not set — bot is open to all Telegram users")
	}
	bot.Use(
		telegram.RecoveryMiddleware(),
		telegram.AuthMiddleware(cfg.AllowedUserIDs),
		telegram.LoggingMiddleware(),
	)

	// ── Command registry ──────────────────────────────────────────────────────
	registry := commands.NewRegistry()
	registry.Register(commands.NewStartCommand(bot, userSvc))
	addTaskCmd := commands.NewAddTaskCommand(bot, userSvc, taskSvc, loc)
	registry.Register(addTaskCmd)
	registry.Register(commands.NewStatusCommand(bot, userSvc, taskSvc))
	registry.Register(commands.NewTasksCommand(bot, userSvc, taskSvc, loc))
	registry.Register(commands.NewReportCommand(bot, userSvc, reportSvc))
	registry.Register(commands.NewDelTaskCommand(bot, userSvc, taskSvc))

	// /done handles both text commands and inline-button callbacks; create once.
	doneCmd := commands.NewDoneCommand(bot, userSvc, taskSvc)
	registry.Register(doneCmd)

	// Push the command list to Telegram so it appears in the "/" menu.
	if err := bot.RegisterCommands([]tgbotapi.BotCommand{
		{Command: "start", Description: "Register and see the welcome message"},
		{Command: "addtask", Description: "Add a new task — /addtask <pts> [recurrence] [date] [HH:MM] <title>"},
		{Command: "tasks", Description: "List pending tasks"},
		{Command: "done", Description: "Mark a task complete — /done <position>"},
		{Command: "status", Description: "Show your points and streak"},
		{Command: "report", Description: "Weekly summary"},
		{Command: "deltask", Description: "Delete a task — /deltask <position>"},
	}); err != nil {
		return nil, err
	}

	// ── Router ────────────────────────────────────────────────────────────────
	router := telegram.NewRouter(registry)
	router.RegisterCallback("done:", doneCmd.Execute)
	router.RegisterCallback("fail:", commands.NewFailHandler(bot, userSvc, taskSvc))
	router.RegisterCallback("confirm_task:", commands.NewConfirmTaskHandler(bot, userSvc, taskSvc, loc))
	router.RegisterCallback("cancel_task:", commands.NewCancelTaskHandler(bot))
	bot.SetHandler(router.Handle)

	// ── Scheduler ─────────────────────────────────────────────────────────────
	// M3 fix: scheduler.New no longer takes a context — the cancellable context
	// is injected at Start time (inside Run) so jobs respect graceful shutdown.
	sched := scheduler.New(
		cfg.MaxSchedulerJobs,
		cron.WithLocation(loc),
		cron.WithLogger(cron.DefaultLogger),
	)

	reminderExpr := fmt.Sprintf("%d %d * * *", cfg.ReminderMinute, cfg.ReminderHour)
	if err := sched.Register("daily_reminder", reminderExpr,
		jobs.DailyReminderJob(bot, userSvc, taskSvc)); err != nil {
		return nil, err
	}
	log.Printf("app: daily reminder scheduled at %02d:%02d (%s)", cfg.ReminderHour, cfg.ReminderMinute, cfg.Timezone)
	if err := sched.Register("daily_reset", "0 0 * * *",
		jobs.DailyResetJob(taskRepo, userRepo, pointsSvc)); err != nil {
		return nil, err
	}
	if err := sched.Register("weekly_report", "0 9 * * 0",
		jobs.WeeklyReportJob(bot, userSvc, reportSvc)); err != nil {
		return nil, err
	}
	if err := sched.Register("task_reminder", "* * * * *",
		jobs.TaskReminderJob(bot, userSvc, taskSvc)); err != nil {
		return nil, err
	}
	if err := sched.Register("nag", "* * * * *",
		jobs.NagJob(bot, userSvc, taskSvc, time.Duration(cfg.NagAfterMinutes)*time.Minute, cfg.MaxNags)); err != nil {
		return nil, err
	}

	log.Printf("app: %d scheduler job(s) registered:", sched.Len())
	for _, j := range sched.Jobs() {
		log.Printf("  %-25s  %s", j.Name, j.Expr)
	}

	return &App{bot: bot, sched: sched}, nil
}

// Run starts the scheduler and long-polls Telegram until ctx is cancelled.
func (a *App) Run(ctx context.Context) error {
	// M3 fix: pass the cancellable context so scheduler jobs are cancelled on shutdown.
	a.sched.Start(ctx)
	defer a.sched.Stop()

	log.Println("app: bot running")
	return a.bot.Run(ctx)
}
