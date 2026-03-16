package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/repository"
)

type quotaRepository struct {
	db *sql.DB
}

// NewQuotaRepository creates a new SQLite-backed QuotaRepository.
func NewQuotaRepository(db *sql.DB) repository.QuotaRepository {
	return &quotaRepository{db: db}
}

func (r *quotaRepository) GetUsage(ctx context.Context, userID int64, date string) (*domain.QuotaUsage, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT user_id, date, task_count, habit_count, pomodoro_count
		 FROM quota_usage WHERE user_id = ? AND date = ?`, userID, date)

	q := &domain.QuotaUsage{}
	err := row.Scan(&q.UserID, &q.Date, &q.TaskCount, &q.HabitCount, &q.PomodoroCount)
	if err == sql.ErrNoRows {
		return &domain.QuotaUsage{UserID: userID, Date: date}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan quota_usage: %w", err)
	}
	return q, nil
}

func (r *quotaRepository) IncrementTasks(ctx context.Context, userID int64, date string) error {
	return r.increment(ctx, userID, date, "task_count")
}

func (r *quotaRepository) IncrementHabits(ctx context.Context, userID int64, date string) error {
	return r.increment(ctx, userID, date, "habit_count")
}

func (r *quotaRepository) IncrementPomodoros(ctx context.Context, userID int64, date string) error {
	return r.increment(ctx, userID, date, "pomodoro_count")
}

func (r *quotaRepository) increment(ctx context.Context, userID int64, date, column string) error {
	// Upsert: insert with count=1, or increment on conflict.
	query := fmt.Sprintf(
		`INSERT INTO quota_usage (user_id, date, %s) VALUES (?, ?, 1)
		 ON CONFLICT (user_id, date) DO UPDATE SET %s = %s + 1`,
		column, column, column,
	)
	_, err := r.db.ExecContext(ctx, query, userID, date)
	if err != nil {
		return fmt.Errorf("increment %s: %w", column, err)
	}
	return nil
}
