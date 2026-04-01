package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Open opens (or creates) a SQLite database file and runs schema migrations.
// It uses modernc.org/sqlite — a pure-Go driver, no CGO required.
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// SQLite supports only one concurrent writer; cap connections accordingly.
	db.SetMaxOpenConns(1)

	if err := migrate(context.Background(), db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return db, nil
}

func applyPragmas(ctx context.Context, db *sql.DB) error {
	pragmas := []string{
		// Enforce FK constraints (OFF by default in SQLite).
		`PRAGMA foreign_keys = ON`,
		// WAL mode: readers don't block writer, crash-safe.
		`PRAGMA journal_mode = WAL`,
		// Wait up to 5 s instead of immediately returning SQLITE_BUSY.
		`PRAGMA busy_timeout = 5000`,
	}
	for _, p := range pragmas {
		if _, err := db.ExecContext(ctx, p); err != nil {
			return fmt.Errorf("pragma %q: %w", p, err)
		}
	}
	return nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	if err := applyPragmas(ctx, db); err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id          INTEGER  PRIMARY KEY AUTOINCREMENT,
		telegram_id INTEGER  UNIQUE NOT NULL,
		username    TEXT     NOT NULL DEFAULT '',
		first_name  TEXT     NOT NULL DEFAULT '',
		points      INTEGER  NOT NULL DEFAULT 0,
		streak      INTEGER  NOT NULL DEFAULT 0,
		created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS tasks (
		id           INTEGER  PRIMARY KEY AUTOINCREMENT,
		user_id      INTEGER  NOT NULL REFERENCES users(id),
		title        TEXT     NOT NULL,
		description  TEXT     NOT NULL DEFAULT '',
		points       INTEGER  NOT NULL DEFAULT 10,
		status       TEXT     NOT NULL DEFAULT 'pending',
		due_at       DATETIME,
		completed_at DATETIME,
		created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS progress (
		id          INTEGER  PRIMARY KEY AUTOINCREMENT,
		user_id     INTEGER  NOT NULL REFERENCES users(id),
		task_id     INTEGER  REFERENCES tasks(id),
		description TEXT     NOT NULL DEFAULT '',
		points      INTEGER  NOT NULL DEFAULT 0,
		created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_tasks_user_id ON tasks(user_id);
	CREATE INDEX IF NOT EXISTS idx_tasks_status  ON tasks(status);
	CREATE INDEX IF NOT EXISTS idx_progress_user ON progress(user_id);
	`

	if _, err := db.ExecContext(ctx, schema); err != nil {
		return err
	}

	// Additive migrations — safe to run on existing databases.
	// SQLite has no ADD COLUMN IF NOT EXISTS before 3.37, so we ignore the
	// "duplicate column" error — it simply means the column already exists.
	_, _ = db.ExecContext(ctx, `ALTER TABLE tasks ADD COLUMN recurrence TEXT NOT NULL DEFAULT ''`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE tasks ADD COLUMN reminded_at DATETIME`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE tasks ADD COLUMN nag_count INTEGER NOT NULL DEFAULT 0`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE tasks ADD COLUMN undo_expires_at DATETIME`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE users ADD COLUMN auth_user_id INTEGER`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE tasks ADD COLUMN last_message_id INTEGER`)

	habitsSchema := `
	CREATE TABLE IF NOT EXISTS hydration (
		id              INTEGER  PRIMARY KEY AUTOINCREMENT,
		user_id         INTEGER  NOT NULL UNIQUE REFERENCES users(id),
		daily_goal      INTEGER  NOT NULL DEFAULT 8,
		current_count   INTEGER  NOT NULL DEFAULT 0,
		last_reset_date TEXT     NOT NULL DEFAULT '',
		next_remind_at  DATETIME,
		created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS exercise_habits (
		id                  INTEGER  PRIMARY KEY AUTOINCREMENT,
		user_id             INTEGER  NOT NULL UNIQUE REFERENCES users(id),
		exercise_time       TEXT     NOT NULL DEFAULT '07:00',
		duration_minutes    INTEGER  NOT NULL DEFAULT 10,
		enabled             INTEGER  NOT NULL DEFAULT 1,
		next_remind_at      DATETIME,
		last_reminded_at    DATETIME,
		exercise_started_at DATETIME,
		last_completed_at   DATETIME,
		created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS exercise_sessions (
		id                  INTEGER  PRIMARY KEY AUTOINCREMENT,
		user_id             INTEGER  NOT NULL REFERENCES users(id),
		name                TEXT     NOT NULL,
		exercise_time       TEXT     NOT NULL DEFAULT '07:00',
		duration_minutes    INTEGER  NOT NULL DEFAULT 10,
		enabled             INTEGER  NOT NULL DEFAULT 1,
		next_remind_at      DATETIME,
		last_reminded_at    DATETIME,
		exercise_started_at DATETIME,
		last_completed_at   DATETIME,
		created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(user_id, name)
	);

	CREATE TABLE IF NOT EXISTS reading_sessions (
		id                  INTEGER  PRIMARY KEY AUTOINCREMENT,
		user_id             INTEGER  NOT NULL REFERENCES users(id),
		name                TEXT     NOT NULL,
		reading_time        TEXT     NOT NULL DEFAULT '20:00',
		duration_minutes    INTEGER  NOT NULL DEFAULT 30,
		enabled             INTEGER  NOT NULL DEFAULT 1,
		next_remind_at      DATETIME,
		last_reminded_at    DATETIME,
		reading_started_at  DATETIME,
		last_completed_at   DATETIME,
		created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(user_id, name)
	);

	CREATE TABLE IF NOT EXISTS pomodoro_sessions (
		id               INTEGER  PRIMARY KEY AUTOINCREMENT,
		user_id          INTEGER  NOT NULL REFERENCES users(id),
		total_pomodoros  INTEGER  NOT NULL,
		current_pomodoro INTEGER  NOT NULL DEFAULT 1,
		phase            TEXT     NOT NULL DEFAULT 'focus',
		phase_started_at DATETIME NOT NULL,
		chat_id          INTEGER  NOT NULL,
		message_id       INTEGER  NOT NULL DEFAULT 0,
		created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_hydration_user       ON hydration(user_id);
	CREATE INDEX IF NOT EXISTS idx_exercise_user        ON exercise_habits(user_id);
	CREATE INDEX IF NOT EXISTS idx_exercise_sessions_user ON exercise_sessions(user_id);
	CREATE INDEX IF NOT EXISTS idx_reading_sessions_user ON reading_sessions(user_id);
	CREATE INDEX IF NOT EXISTS idx_pomodoro_user        ON pomodoro_sessions(user_id);
	CREATE INDEX IF NOT EXISTS idx_pomodoro_phase ON pomodoro_sessions(phase);
	`
	if _, err := db.ExecContext(ctx, habitsSchema); err != nil {
		return fmt.Errorf("habits schema: %w", err)
	}

	// Migrate existing exercise_habits rows to exercise_sessions as "default".
	_, _ = db.ExecContext(ctx, `
		INSERT OR IGNORE INTO exercise_sessions
			(user_id, name, exercise_time, duration_minutes, enabled,
			 next_remind_at, last_reminded_at, exercise_started_at, last_completed_at,
			 created_at, updated_at)
		SELECT user_id, 'default', exercise_time, duration_minutes, enabled,
			   next_remind_at, last_reminded_at, exercise_started_at, last_completed_at,
			   created_at, updated_at
		FROM exercise_habits
	`)

	notifSchema := `
	CREATE TABLE IF NOT EXISTS notification_queue (
		id         INTEGER  PRIMARY KEY AUTOINCREMENT,
		user_id    INTEGER  NOT NULL REFERENCES users(id),
		event_type TEXT     NOT NULL,
		payload    TEXT     NOT NULL DEFAULT '{}',
		delivered  INTEGER  NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_nq_pending ON notification_queue(delivered, created_at);
	`
	if _, err := db.ExecContext(ctx, notifSchema); err != nil {
		return fmt.Errorf("notification schema: %w", err)
	}

	tagsSchema := `
	CREATE TABLE IF NOT EXISTS tags (
		id      INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL REFERENCES users(id),
		name    TEXT    NOT NULL,
		color   TEXT    NOT NULL DEFAULT '',
		UNIQUE(user_id, name)
	);

	CREATE TABLE IF NOT EXISTS task_tags (
		task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
		tag_id  INTEGER NOT NULL REFERENCES tags(id)  ON DELETE CASCADE,
		PRIMARY KEY (task_id, tag_id)
	);

	CREATE INDEX IF NOT EXISTS idx_tags_user ON tags(user_id);
	CREATE INDEX IF NOT EXISTS idx_task_tags_task ON task_tags(task_id);
	CREATE INDEX IF NOT EXISTS idx_task_tags_tag ON task_tags(tag_id);
	`
	if _, err := db.ExecContext(ctx, tagsSchema); err != nil {
		return fmt.Errorf("tags schema: %w", err)
	}

	return nil
}
