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
	"github.com/baiest/discipline/internal/notifier"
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
	hydrationRepo := sqliterepo.NewHydrationRepository(db)
	exerciseRepo := sqliterepo.NewExerciseSessionRepository(db)
	readingRepo := sqliterepo.NewReadingSessionRepository(db)
	pomodoroRepo := sqliterepo.NewPomodoroRepository(db)
	notifRepo := sqliterepo.NewNotificationRepository(db)
	tagRepo := sqliterepo.NewTagRepository(db)

	// ── Notifier ─────────────────────────────────────────────────────────
	appNotifier := notifier.NewQueueNotifier(notifRepo)

	// ── Services ──────────────────────────────────────────────────────────────
	userSvc := services.NewUserService(userRepo)
	taskSvc := services.NewTaskService(taskRepo, progRepo, userRepo, cfg.UndoExpiresMinutes, loc)
	pointsSvc := services.NewPointsService(userRepo, progRepo)
	reportSvc := services.NewReportService(userRepo, taskRepo, progRepo)
	hydrationSvc := services.NewHydrationService(hydrationRepo)
	exerciseSvc := services.NewExerciseService(exerciseRepo)
	readingSvc := services.NewReadingService(readingRepo)
	pomodoroSvc := services.NewPomodoroService(pomodoroRepo, pointsSvc)
	tagSvc := services.NewTagService(tagRepo, taskRepo)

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
	addTaskCmd := commands.NewAddTaskCommand(bot, userSvc, taskSvc, tagSvc, loc, cfg.ReminderHour, cfg.ReminderMinute)
	registry.Register(addTaskCmd)
	registry.Register(commands.NewStatusCommand(bot, userSvc, taskSvc, hydrationSvc, exerciseSvc, pomodoroSvc, reportSvc, tagSvc, loc))
	registry.Register(commands.NewTasksCommand(bot, userSvc, taskSvc, tagSvc, loc))
	registry.Register(commands.NewReportCommand(bot, userSvc, reportSvc, tagSvc))
	registry.Register(commands.NewDelTaskCommand(bot, userSvc, taskSvc))
	registry.Register(commands.NewTagsCommand(bot, userSvc, taskSvc, tagSvc))

	// doneCmd handles "done:<id>" callbacks from reminder/nag buttons (direct completion).
	// It is NOT registered as a text command — use /tasks done <position> instead.
	doneCmd := commands.NewDoneCommand(bot, userSvc, taskSvc)
	registry.Register(commands.NewWaterCommand(bot, userSvc, hydrationSvc, pointsSvc, loc))
	registry.Register(commands.NewExerciseCommand(bot, userSvc, exerciseSvc, pointsSvc, loc))
	registry.Register(commands.NewReadingCommand(bot, userSvc, readingSvc, pointsSvc, loc))
	registry.Register(commands.NewPomodoroCommand(bot, userSvc, pomodoroSvc))
	registry.Register(commands.NewLinkCommand(bot, cfg.JWTSecret, cfg.AuthPublicURL, cfg.LoginFlowMode))

	// Push the command list to Telegram so it appears in the "/" menu.
	if err := bot.RegisterCommands([]tgbotapi.BotCommand{
		{Command: "start", Description: "Register and see the welcome message"},
		{Command: "addtask", Description: "/addtask <pts> [daily|weekly|biweekly|monthly] [date] [HH:MM] <title> [#tags]"},
		{Command: "tasks", Description: "/tasks [#tag] — list pending tasks, optionally filtered by tag"},
		{Command: "tags", Description: "/tags (list) | add <name> | del <name> | set <pos> #tags"},
		{Command: "status", Description: "Show points, streak, and tag statistics"},
		{Command: "report", Description: "Weekly summary with stats by tag"},
		{Command: "deltask", Description: "/deltask <position> — delete a task"},
		{Command: "water", Description: "/water <goal> — set daily glasses, or /water drunk to log intake"},
		{Command: "exercise", Description: "/exercise add|remove|enable|disable|list|start|done|skip <name>"},
		{Command: "reading", Description: "/reading add|remove|enable|disable|list|start|done|skip <name>"},
		{Command: "pomodoro", Description: "/pomodoro <minutes> — start a work session"},
		{Command: "login", Description: "Get a link to access the dashboard"},
	}); err != nil {
		return nil, err
	}

	// ── Router ────────────────────────────────────────────────────────────────
	router := telegram.NewRouter(registry, bot)
	router.RegisterCallback("done:", doneCmd.Execute)
	router.RegisterCallback("done_preview:", commands.NewDonePreviewHandler(bot, userSvc, taskSvc, loc))
	router.RegisterCallback("done_confirm:", commands.NewDoneConfirmHandler(bot, userSvc, taskSvc))
	router.RegisterCallback("done_cancel:", commands.NewDoneCancelHandler(bot))
	router.RegisterCallback("undo:", commands.NewUndoHandler(bot, userSvc, taskSvc, cfg.UndoExpiresMinutes))
	router.RegisterCallback("undo_history:", commands.NewUndoHistoryHandler(bot, userSvc, taskSvc))
	router.RegisterCallback("fail:", commands.NewFailHandler(bot, userSvc, taskSvc))
	router.RegisterCallback("confirm_task:", commands.NewConfirmTaskHandler(bot, userSvc, taskSvc, tagSvc, loc, cfg.ReminderHour, cfg.ReminderMinute))
	router.RegisterCallback("cancel_task:", commands.NewCancelTaskHandler(bot))
	// Hydration callbacks.
	router.RegisterCallback("water_drank:", commands.NewWaterDrankHandler(bot, userSvc, hydrationSvc, pointsSvc, loc))
	router.RegisterCallback("water_snooze:", commands.NewWaterSnoozeHandler(bot, userSvc, hydrationSvc))
	// Exercise callbacks.
	router.RegisterCallback("exercise_start:", commands.NewExerciseStartHandler(bot, userSvc, exerciseSvc))
	router.RegisterCallback("exercise_skip:", commands.NewExerciseSkipHandler(bot, userSvc, exerciseSvc))
	// Reading callbacks.
	router.RegisterCallback("reading_start:", commands.NewReadingStartHandler(bot, userSvc, readingSvc))
	router.RegisterCallback("reading_skip:", commands.NewReadingSkipHandler(bot, userSvc, readingSvc))
	// Pomodoro callbacks.
	router.RegisterCallback("pomodoro_start:", commands.NewPomodoroStartHandler(bot, userSvc, pomodoroSvc))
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
		jobs.DailyReminderJob(bot, userSvc, taskSvc, appNotifier)); err != nil {
		return nil, err
	}
	log.Printf("app: daily reminder scheduled at %02d:%02d (%s)", cfg.ReminderHour, cfg.ReminderMinute, cfg.Timezone)
	if err := sched.Register("recurring_morning_nag", reminderExpr,
		jobs.RecurringMorningNagJob(bot, userSvc, taskSvc, loc, cfg.SleepStartHour, cfg.SleepEndHour)); err != nil {
		return nil, err
	}
	if err := sched.Register("daily_reset", "0 0 * * *",
		jobs.DailyResetJob(taskRepo, userRepo, progRepo, pointsSvc, appNotifier)); err != nil {
		return nil, err
	}
	if err := sched.Register("weekly_report", "0 9 * * 0",
		jobs.WeeklyReportJob(bot, userSvc, reportSvc)); err != nil {
		return nil, err
	}
	if err := sched.Register("task_reminder", "* * * * *",
		jobs.TaskReminderJob(bot, userSvc, taskSvc, appNotifier, loc, cfg.SleepStartHour, cfg.SleepEndHour)); err != nil {
		return nil, err
	}
	if err := sched.Register("nag", "* * * * *",
		jobs.NagJob(bot, userSvc, taskSvc,
			time.Duration(cfg.NagAfterMinutes)*time.Minute,
			time.Duration(cfg.RecurringNagIntervalMinutes)*time.Minute,
			cfg.MaxNags, appNotifier, loc, cfg.SleepStartHour, cfg.SleepEndHour)); err != nil {
		return nil, err
	}
	if err := sched.Register("hydration_reminder", "* * * * *",
		jobs.HydrationReminderJob(bot, userSvc, hydrationSvc, loc, cfg.SleepStartHour, cfg.SleepEndHour, appNotifier)); err != nil {
		return nil, err
	}
	if err := sched.Register("exercise_job", "* * * * *",
		jobs.ExerciseJob(bot, userSvc, exerciseSvc, pointsSvc, loc, appNotifier)); err != nil {
		return nil, err
	}
	if err := sched.Register("reading_job", "* * * * *",
		jobs.ReadingJob(bot, userSvc, readingSvc, pointsSvc, loc, appNotifier)); err != nil {
		return nil, err
	}
	if err := sched.Register("pomodoro_ticker", "* * * * *",
		jobs.PomodoroTickerJob(bot, userSvc, pomodoroSvc, appNotifier)); err != nil {
		return nil, err
	}
	goodMorningExpr := fmt.Sprintf("0 %d * * *", cfg.SleepEndHour)
	if err := sched.Register("good_morning", goodMorningExpr,
		jobs.GoodMorningJob(bot, userSvc, taskSvc, appNotifier)); err != nil {
		return nil, err
	}
	log.Printf("app: good morning greeting scheduled at %02d:00 (%s)", cfg.SleepEndHour, cfg.Timezone)
	goodNightExpr := fmt.Sprintf("0 %d * * *", cfg.SleepStartHour)
	if err := sched.Register("good_night", goodNightExpr,
		jobs.GoodNightJob(bot, userSvc, taskSvc, reportSvc, loc, appNotifier)); err != nil {
		return nil, err
	}
	log.Printf("app: good night greeting scheduled at %02d:00 (%s)", cfg.SleepStartHour, cfg.Timezone)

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
