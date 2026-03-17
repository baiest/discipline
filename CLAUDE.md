# Discipline Bot — CLAUDE.md

Personal Telegram productivity bot written in Go. Tracks tasks, awards points,
sends due-time reminders, and nags the user for ignored tasks.

## Stack

| Concern | Library |
|---------|---------|
| Language | Go 1.22, module `github.com/baiest/discipline` |
| Telegram | `github.com/go-telegram-bot-api/telegram-bot-api/v5` |
| Database | `modernc.org/sqlite` (pure Go, no CGO) |
| Scheduler | `github.com/robfig/cron/v3` |

## Directory layout

```
cmd/bot/main.go                  — entrypoint: loads config, calls app.New + app.Run
cmd/dump_db/main.go              — dev utility: dumps tasks table to stdout

internal/
  app/app.go                     — DI root: wires repos → services → commands → router → scheduler
  config/config.go               — env-var config (see Config section below)
  domain/models.go               — pure domain types: User, Task, Progress, Report

  repository/
    interfaces.go                — TaskRepository, UserRepository, ProgressRepository, AtomicPointsRepository
    sqlite/db.go                 — Open() + migrate() — schema + additive ALTER TABLE migrations
    sqlite/task_repository.go    — SQLite TaskRepository impl
    sqlite/user_repository.go    — SQLite UserRepository + AddPoints (atomic)
    sqlite/progress_repository.go

  services/
    interfaces.go                — TaskService, UserService, PointsService, ReportService
    task_service.go              — business logic (CompleteTask, FailTask, SnoozeTask, …)
    user_service.go
    points_service.go
    report_service.go

  commands/
    command.go                   — Command interface { Name() string; Execute(ctx, update) error }
    registry.go                  — Registry: maps command name → Command
    tasks.go                     — /tasks  + resolveTaskID() + taskLine() + escapeMD() helpers
    addtask.go                   — /addtask
    done.go                      — /done  (text command + "done:" inline callback)
    deltask.go                   — /deltask
    snooze.go                    — "fail:" inline callback handler (NewFailHandler)
    start.go                     — /start
    status.go                    — /status
    report.go                    — /report

  telegram/
    bot.go                       — Bot: long-poll loop, middleware chain, worker pool (50)
    router.go                    — Router: dispatches commands and prefix-keyed callbacks
    middleware.go                — RecoveryMiddleware, AuthMiddleware, LoggingMiddleware
    sender.go                    — Sender interface { Send, AnswerCallback }

  scheduler/
    scheduler.go                 — thin wrapper over cron.Cron with context support
    jobs/
      task_reminder.go           — fires when due_at <= now and reminded_at IS NULL
      nag.go                     — scolds user for overdue tasks; 4 severity levels
      reminder.go                — daily morning summary (all users)
      reset.go                   — midnight: marks tasks overdue + deducts points
      weekly_report.go           — Sunday 9 AM report
```

## Domain types

### TaskStatus (`internal/domain/models.go`)

| Value | Meaning |
|-------|---------|
| `pending` | Active — shown in /tasks, eligible for reminders and nags |
| `done` | Completed — hidden from /tasks, points awarded |
| `overdue` | Ignored past max nags — shown in /tasks (user can still do them), no more nags |
| `failed` | User tapped "Now I can't" — hidden from /tasks, no nags, no points |

### Recurrence

`""` · `"daily"` · `"weekly"` · `"biweekly"` · `"monthly"`

On `CompleteTask`, if `recurrence != ""` a new task is created for the next
occurrence automatically.

## Database schema

```sql
-- users
id, telegram_id (UNIQUE), username, first_name, points, streak, created_at, updated_at

-- tasks
id, user_id (FK→users), title, description, points, status, due_at, completed_at,
created_at, updated_at,
recurrence,    -- additive migration
reminded_at,   -- additive migration; set when first reminder sent, cleared on snooze
nag_count      -- additive migration; incremented each nag, reset to 0 on snooze

-- progress  (immutable log)
id, user_id, task_id (nullable), description, points, created_at
```

**Pragmas:** `foreign_keys=ON`, `journal_mode=WAL`, `busy_timeout=5000`
**Migrations:** additive `ALTER TABLE … ADD COLUMN` — safe to re-run on existing DB.
**SQLite concurrency:** `SetMaxOpenConns(1)` — only one concurrent writer.

### Adding a new column

Add an `ALTER TABLE … ADD COLUMN` line in `db.go:migrate()` (ignored if column exists).

## Bot commands

| Command | Syntax | Handler |
|---------|--------|---------|
| `/start` | `/start` | `start.go` |
| `/addtask` | `/addtask <pts> [daily\|weekly\|biweekly\|monthly] [HH:MM] <title>` | `addtask.go` |
| `/tasks` | `/tasks` | `tasks.go` — shows numbered list 1. 2. 3… sorted by due_at |
| `/done` | `/done <position>` | `done.go` — resolves position from pending list |
| `/deltask` | `/deltask <position>` | `deltask.go` — resolves position from pending list |
| `/status` | `/status` | `status.go` |
| `/report` | `/report` | `report.go` |

**Positional index resolution** (`resolveTaskID` in `tasks.go`): text commands `/done`
and `/deltask` accept a 1-based index from the `/tasks` listing. The function
re-fetches the sorted pending list at execution time and maps index → task ID.

## Inline callback prefixes (router.go / app.go)

| Prefix | Handler | Registered in |
|--------|---------|---------------|
| `done:` | `doneCmd.Execute` | `app.go` |
| `fail:` | `NewFailHandler` (`snooze.go`) | `app.go` |

Callback data format: `<prefix><taskID>` e.g. `done:42`, `fail:7`.

The `done:` handler is the same struct as the `/done` command; for callbacks
it reads the task ID directly (no positional resolution needed).

## Scheduler jobs

| Job | Cron | File | What it does |
|-----|------|------|--------------|
| `task_reminder` | `* * * * *` | `task_reminder.go` | Sends reminder when `due_at <= now` and `reminded_at IS NULL`. Marks reminded before sending (prevents duplicates). Buttons: ✅ Done / ❌ Now I can't |
| `nag` | `* * * * *` | `nag.go` | Finds pending tasks where `reminded_at < now-nagAfter` and `nag_count < maxNags`. Sends scolding message (4 severity levels). On last nag: marks overdue. Buttons: ✅ Done / ❌ Now I can't |
| `daily_reminder` | configurable | `reminder.go` | Morning summary to all users |
| `daily_reset` | `0 0 * * *` | `reset.go` | Marks old pending tasks overdue, deducts `points/2` |
| `weekly_report` | `0 9 * * 0` | `weekly_report.go` | Sunday report |

**Nag severity levels** (in `nag.go`):

| Level | Trigger (ratio = nag_count/maxNags) | Tone |
|-------|--------------------------------------|------|
| 0 | ratio < 0.25 | gentle |
| 1 | ratio < 0.50 | pressure |
| 2 | ratio < 0.75 | aggressive |
| 3+ | ratio >= 0.75 | savage |

## Config (env vars)

| Var | Default | Description |
|-----|---------|-------------|
| `TELEGRAM_TOKEN` | required | Bot token from @BotFather |
| `DATABASE_URL` | `discipline.db` | SQLite file path |
| `ALLOWED_USER_IDS` | `` (open) | Comma-separated Telegram user IDs |
| `DEBUG` | `false` | Enables verbose Telegram API logging |
| `TIMEZONE` | `UTC` | IANA timezone for scheduler |
| `REMINDER_TIME` | `08:00` | Daily reminder time HH:MM |
| `NAG_AFTER_MINUTES` | `15` | Minutes after due-time before first nag |
| `MAX_NAGS` | `3` | Max nag messages before task → overdue |
| `MAX_SCHEDULER_JOBS` | `10` | Hard cap on registered cron jobs |
| `JWT_SECRET` | `` (disabled) | HMAC secret for Telegram account linking JWTs; if empty, `/login` is disabled |
| `AUTH_PUBLIC_URL` | `http://localhost:8081` | Base URL of Auth Service (must be public if `LOGIN_FLOW_MODE=url`) |
| `LOGIN_FLOW_MODE` | `url` | `url` (production, Telegram URL button) or `callback` (development, sends token in callback) |

## Key implementation patterns

### Atomic operations (no races)

- **CompleteTask** — `CompleteIfPending`: single `UPDATE … WHERE status != 'done'`
  — only one concurrent goroutine gets `rows_affected == 1`.
- **AddPoints** — `UPDATE users SET points = MAX(0, points + ?)` — no read-modify-write.

### Security

- Auth middleware: rejects updates from users not in `ALLOWED_USER_IDS`.
- Markdown injection: user-supplied strings are escaped with `escapeMD()` before
  embedding in Markdown messages (`*`, `_`, `` ` ``, `[` → escaped).
- No internal error details sent to users — only generic messages; real errors logged.
- No full message text in logs (PII).

### Adding a new command

1. Create `internal/commands/mycommand.go` implementing `Command` interface.
2. Register in `app.go`: `registry.Register(commands.NewMyCommand(bot, userSvc, taskSvc))`.
3. Add to `bot.RegisterCommands([]tgbotapi.BotCommand{…})` in `app.go`.

### Adding a new callback

1. Create handler func with signature `func(ctx context.Context, update tgbotapi.Update) error`.
2. Register in `app.go`: `router.RegisterCallback("myprefix:", handlerFunc)`.
3. Emit buttons with `fmt.Sprintf("myprefix:%d", task.ID)` as callback data.

### Adding a new scheduler job

1. Create `internal/scheduler/jobs/myjob.go` returning `func(ctx context.Context)`.
2. Register in `app.go`: `sched.Register("my_job", "* * * * *", jobs.MyJob(…))`.

## Coding conventions

- Spanish for conversation, English for all code and comments.
- No CGO — keep `modernc.org/sqlite` (pure Go).
- Non-root Docker user: `botuser:botgroup`.
- Avoid `context.Background()` in jobs — always propagate the app context for graceful shutdown.
- Task listing uses **1-based positional indices**, never raw DB IDs in user-facing text.
