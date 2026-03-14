# Discipline Bot

A production-ready Telegram bot for habit tracking, task management, and points-based accountability — written in Go.

---

## Features

- **Task tracking** — create and manage personal tasks, each worth a configurable number of points
- **Points system** — earn points by completing tasks; lose points for overdue ones
- **Streaks** — consecutive completion days tracked per user
- **Scheduled jobs** — daily morning reminders, midnight overdue sweep, Sunday weekly reports
- **Inline buttons** — complete tasks directly from the `/tasks` list without typing
- **Allowlist auth** — restrict the bot to specific Telegram user IDs

---

## Bot Commands

| Command | Description |
|---------|-------------|
| `/start` | Register and see the welcome message |
| `/tasks` | List all pending tasks with inline "Done" buttons |
| `/status` | Show current points, streak, and pending task count |
| `/done <id>` | Mark task `<id>` as complete and earn its points |
| `/report` | Show a weekly summary of points, streak, and task stats |

---

## Architecture

The project follows a clean, layered architecture with strict dependency direction and no global state.

```
cmd/bot/main.go              ← entry point, signal handling

internal/
├── domain/                  ← pure domain types (User, Task, Progress, Report)
│   └── models.go
├── config/                  ← environment variable loading
│   └── config.go
├── repository/              ← persistence interfaces
│   ├── interfaces.go
│   └── sqlite/              ← SQLite implementation (pure Go, no CGO)
│       ├── db.go            ← connection + schema migrations + PRAGMAs
│       ├── user_repository.go
│       ├── task_repository.go
│       └── progress_repository.go
├── services/                ← business logic (independent of Telegram)
│   ├── interfaces.go
│   ├── user_service.go
│   ├── task_service.go
│   ├── points_service.go
│   └── report_service.go
├── commands/                ← one file per bot command
│   ├── command.go           ← Command interface
│   ├── registry.go          ← command registry + dispatcher
│   ├── start.go
│   ├── status.go
│   ├── tasks.go
│   ├── done.go
│   └── report.go
├── telegram/                ← Telegram I/O (bot, sender, router, middleware)
│   ├── sender.go            ← Sender interface (commands depend on this, not the bot)
│   ├── bot.go               ← long-polling loop, worker pool
│   ├── middleware.go        ← logging, recovery, auth
│   └── router.go            ← command + callback dispatcher
├── scheduler/               ← cron wrapper
│   ├── scheduler.go
│   └── jobs/
│       ├── reminder.go      ← daily 08:00 morning nudge
│       ├── reset.go         ← midnight overdue sweep + penalty
│       └── weekly_report.go ← Sunday 09:00 weekly summary
└── app/
    └── app.go               ← dependency injection / wiring
```

### Dependency graph

```
domain ← repository ← repository/sqlite
domain ← services   ← app
                          ↑
telegram ← commands ← app
scheduler/jobs ← app
```

No circular dependencies. `services` has zero knowledge of Telegram; `telegram` has zero knowledge of the database.

---

## Getting Started

### Prerequisites

- Go 1.24+
- A Telegram bot token — create one via [@BotFather](https://t.me/BotFather)
- Your Telegram user ID — get it from [@userinfobot](https://t.me/userinfobot)

### 1. Clone and configure

```bash
git clone https://github.com/your-username/discipline.git
cd discipline
cp .env.example .env
```

Edit `.env`:

```env
TELEGRAM_TOKEN=your_bot_token_here
ALLOWED_USER_IDS=123456789        # your Telegram user ID
TIMEZONE=Europe/Madrid            # or America/New_York, UTC, etc.
```

### 2. Run locally

```bash
make run
# or
go run ./cmd/bot
```

### 3. Build a binary

```bash
make build
./bin/bot
```

---

## Docker

The project ships with a `docker-compose.yml`. All secrets live exclusively in `.env` — they are never written into the Compose file or passed as CLI flags.

### 1. Prepare the environment file

```bash
cp .env.example .env
```

Edit `.env` with your real values (this file is `.gitignore`d and never committed):

```env
TELEGRAM_TOKEN=your_bot_token_here
ALLOWED_USER_IDS=123456789
TIMEZONE=Europe/Madrid
```

### 2. Start

```bash
docker compose up -d
```

That's it. Compose reads `.env` via the `env_file` directive and injects the variables into the container at runtime — no secrets in the Compose file, no secrets on the command line, no secrets in shell history.

### 3. Useful commands

```bash
docker compose logs -f          # follow logs
docker compose restart bot      # restart after a config change
docker compose down             # stop and remove the container
docker compose down -v          # also remove the data volume
```

### How it works

`docker-compose.yml` uses `env_file: .env`, which tells Compose to read the file and pass each line as an environment variable into the container. The Compose file itself contains no secret values:

```yaml
services:
  bot:
    build: .
    restart: unless-stopped
    env_file:
      - .env
    volumes:
      - discipline-data:/app/data

volumes:
  discipline-data:
```

The SQLite database is persisted in the named volume `discipline-data` across restarts. The container runs as a non-root user (`botuser:botgroup`).

---

## Configuration

All configuration is via environment variables.

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `TELEGRAM_TOKEN` | ✅ | — | Bot token from @BotFather |
| `ALLOWED_USER_IDS` | ⚠️ | *(open)* | Comma-separated Telegram user IDs. Empty = open to all users (not recommended) |
| `DATABASE_URL` | | `discipline.db` | Path to the SQLite file |
| `DATABASE_DRIVER` | | `sqlite` | `sqlite` or `postgres` (postgres requires a custom repository implementation) |
| `TIMEZONE` | | `UTC` | IANA timezone name for the scheduler (e.g. `Europe/Berlin`) |
| `DEBUG` | | `false` | Enables verbose Telegram API logging. **Warning:** prints the bot token to stdout |

---

## Scheduled Jobs

| Job | Schedule | Action |
|-----|----------|--------|
| `daily_reminder` | Every day at 08:00 | Sends each user their pending task count |
| `daily_reset` | Every day at 00:00 | Marks overdue tasks; deducts 50% of their points as a penalty |
| `weekly_report` | Every Sunday at 09:00 | Sends a full weekly summary to each user |

All schedules use standard 5-field cron expressions and respect the configured `TIMEZONE`.

---

## Extending the Bot

### Adding a new command

1. Create `internal/commands/mycommand.go`:

```go
package commands

import (
    "context"
    "fmt"

    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
    "github.com/discipline/internal/telegram"
)

type myCommand struct{ sender telegram.Sender }

func NewMyCommand(sender telegram.Sender) Command {
    return &myCommand{sender: sender}
}

func (c *myCommand) Name() string { return "mycommand" }

func (c *myCommand) Execute(ctx context.Context, update tgbotapi.Update) error {
    reply := tgbotapi.NewMessage(update.Message.Chat.ID, "Hello!")
    return c.sender.Send(ctx, reply)
}
```

2. Register it in `internal/app/app.go`:

```go
registry.Register(commands.NewMyCommand(bot))
```

### Adding a new scheduled job

```go
// internal/scheduler/jobs/myjob.go
func MyJob(/* deps */) func(ctx context.Context) {
    return func(ctx context.Context) {
        // job logic
    }
}
```

```go
// internal/app/app.go
sched.Register("my_job", "0 12 * * *", jobs.MyJob(/* deps */))
```

### Swapping the database

Implement the three interfaces in `internal/repository/interfaces.go` for your target database, then wire them in `app.go`. The rest of the codebase requires no changes.

---

## Security

| Control | Implementation |
|---------|---------------|
| Non-root container | `botuser:botgroup` in the Docker runtime stage |
| User allowlist | `AuthMiddleware` rejects unknown Telegram IDs silently |
| Atomic points | SQL `UPDATE … SET points = MAX(0, points + ?)` — no read-modify-write race |
| TOCTOU-safe completion | `CompleteIfPending` — single `UPDATE WHERE status != 'done'`, checks `RowsAffected` |
| SQL injection | All queries use `?` parameterized placeholders |
| No PII in logs | Message body is never logged; only command names and callback IDs |
| No internal errors to users | Generic messages shown; full errors stay in server logs |
| Markdown injection | User-supplied strings escaped before Markdown embedding |
| Goroutine cap | Worker pool of 50 prevents memory exhaustion from message floods |
| SQLite integrity | `PRAGMA foreign_keys=ON`, `journal_mode=WAL`, `busy_timeout=5000` |

---

## Development

```bash
make run          # run with hot env from .env
make build        # compile to bin/bot
make test         # go test -race -cover ./...
make lint         # golangci-lint run ./...
make tidy         # go mod tidy
make docker-build # docker build -t discipline-bot .
```

---

## Dependencies

| Package | Purpose |
|---------|---------|
| [`go-telegram-bot-api/telegram-bot-api/v5`](https://github.com/go-telegram-bot-api/telegram-bot-api) | Telegram Bot API client |
| [`robfig/cron/v3`](https://github.com/robfig/cron) | Cron scheduler |
| [`modernc.org/sqlite`](https://gitlab.com/cznic/sqlite) | Pure-Go SQLite driver (no CGO) |

---

## License

MIT
