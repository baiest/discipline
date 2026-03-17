package auth

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// botUserLinker links bot users (users table in the bot DB) to auth users
// by setting auth_user_id on the users row matching the given telegram_id.
type botUserLinker struct {
	db *sql.DB
}

func newBotUserLinker(botDSN string) (*botUserLinker, error) {
	db, err := sql.Open("sqlite", botDSN)
	if err != nil {
		return nil, fmt.Errorf("open bot db for linker: %w", err)
	}
	db.SetMaxOpenConns(1)
	// Apply minimal pragmas.
	for _, p := range []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
	} {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("pragma %q: %w", p, err)
		}
	}
	return &botUserLinker{db: db}, nil
}

func (l *botUserLinker) LinkBotUser(ctx context.Context, telegramID, authUserID int64) error {
	res, err := l.db.ExecContext(ctx,
		`UPDATE users SET auth_user_id = ?, updated_at = ? WHERE telegram_id = ?`,
		authUserID, time.Now().UTC().Format("2006-01-02 15:04:05"), telegramID)
	if err != nil {
		return fmt.Errorf("link bot user: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		log.Printf("[auth] bot user with telegram_id=%d not found; skipping link", telegramID)
	} else {
		log.Printf("[auth] linked bot user telegram_id=%d → auth_user_id=%d", telegramID, authUserID)
	}
	return nil
}

func (l *botUserLinker) Close() error {
	return l.db.Close()
}
