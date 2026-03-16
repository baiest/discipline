package sqlite

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	_ "modernc.org/sqlite"
)

// Open creates (or opens) the auth SQLite database and runs migrations.
func Open(dataSourceName string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("open auth db: %w", err)
	}

	// Single writer — same pattern as the bot DB.
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return nil, fmt.Errorf("pragma %q: %w", p, err)
		}
	}

	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("migrate auth db: %w", err)
	}

	return db, nil
}

func migrate(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS roles (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			slug       TEXT NOT NULL UNIQUE,
			name       TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS permissions (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			slug TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL
		)`,

		`CREATE TABLE IF NOT EXISTS role_permissions (
			role_id       INTEGER NOT NULL REFERENCES roles(id),
			permission_id INTEGER NOT NULL REFERENCES permissions(id),
			PRIMARY KEY (role_id, permission_id)
		)`,

		`CREATE TABLE IF NOT EXISTS plans (
			id             INTEGER PRIMARY KEY AUTOINCREMENT,
			slug           TEXT NOT NULL UNIQUE,
			name           TEXT NOT NULL,
			max_tasks      INTEGER NOT NULL DEFAULT 0,
			max_habits     INTEGER NOT NULL DEFAULT 0,
			max_pomodoros  INTEGER NOT NULL DEFAULT 0,
			price_monthly  INTEGER NOT NULL DEFAULT 0,
			is_active      INTEGER NOT NULL DEFAULT 1,
			created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS auth_users (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			email         TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			first_name    TEXT NOT NULL DEFAULT '',
			last_name     TEXT NOT NULL DEFAULT '',
			role_id       INTEGER NOT NULL REFERENCES roles(id),
			plan_id       INTEGER REFERENCES plans(id),
			is_active     INTEGER NOT NULL DEFAULT 1,
			created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS subscriptions (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL REFERENCES auth_users(id),
			plan_id    INTEGER NOT NULL REFERENCES plans(id),
			status     TEXT NOT NULL DEFAULT 'active',
			start_date DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			end_date   DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		`CREATE TABLE IF NOT EXISTS quota_usage (
			user_id        INTEGER NOT NULL REFERENCES auth_users(id),
			date           TEXT NOT NULL,
			task_count     INTEGER NOT NULL DEFAULT 0,
			habit_count    INTEGER NOT NULL DEFAULT 0,
			pomodoro_count INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (user_id, date)
		)`,

		// Seed default roles.
		`INSERT OR IGNORE INTO roles (slug, name) VALUES ('admin', 'Administrator')`,
		`INSERT OR IGNORE INTO roles (slug, name) VALUES ('user', 'User')`,

		// Seed default permissions.
		`INSERT OR IGNORE INTO permissions (slug, name) VALUES ('tasks.create', 'Create tasks')`,
		`INSERT OR IGNORE INTO permissions (slug, name) VALUES ('tasks.complete', 'Complete tasks')`,
		`INSERT OR IGNORE INTO permissions (slug, name) VALUES ('tasks.delete', 'Delete tasks')`,
		`INSERT OR IGNORE INTO permissions (slug, name) VALUES ('habits.create', 'Create habits')`,
		`INSERT OR IGNORE INTO permissions (slug, name) VALUES ('pomodoro.start', 'Start pomodoro')`,
		`INSERT OR IGNORE INTO permissions (slug, name) VALUES ('admin.users', 'Manage users')`,
		`INSERT OR IGNORE INTO permissions (slug, name) VALUES ('admin.plans', 'Manage plans')`,

		// Grant all permissions to admin role (id=1).
		`INSERT OR IGNORE INTO role_permissions (role_id, permission_id)
		 SELECT 1, id FROM permissions`,

		// Grant basic permissions to user role (id=2).
		`INSERT OR IGNORE INTO role_permissions (role_id, permission_id)
		 SELECT 2, id FROM permissions WHERE slug NOT LIKE 'admin.%'`,

		// Additive migration: telegram_id on auth_users.
		`ALTER TABLE auth_users ADD COLUMN telegram_id INTEGER UNIQUE`,

		// Seed free plan.
		`INSERT OR IGNORE INTO plans (slug, name, max_tasks, max_habits, max_pomodoros, price_monthly)
		 VALUES ('free', 'Free', 10, 3, 5, 0)`,
		`INSERT OR IGNORE INTO plans (slug, name, max_tasks, max_habits, max_pomodoros, price_monthly)
		 VALUES ('pro', 'Pro', 0, 0, 0, 999)`,
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			// ALTER TABLE … ADD COLUMN is safe to re-run: ignore "duplicate column" errors.
			if strings.Contains(err.Error(), "duplicate column") {
				continue
			}
			log.Printf("[auth-migrate] failed: %s — %v", stmt[:60], err)
			return fmt.Errorf("migrate: %w", err)
		}
	}

	log.Println("[auth-migrate] done")
	return nil
}
