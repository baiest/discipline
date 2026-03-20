package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

type hydrationRepository struct {
	db *sql.DB
}

// NewHydrationRepository returns a SQLite-backed HydrationRepository.
func NewHydrationRepository(db *sql.DB) *hydrationRepository {
	return &hydrationRepository{db: db}
}

func (r *hydrationRepository) Upsert(ctx context.Context, h *domain.HydrationHabit) error {
	now := fmtTime(time.Now().UTC())
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO hydration (user_id, daily_goal, current_count, last_reset_date, next_remind_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   daily_goal      = excluded.daily_goal,
		   current_count   = excluded.current_count,
		   last_reset_date = excluded.last_reset_date,
		   next_remind_at  = excluded.next_remind_at,
		   updated_at      = excluded.updated_at`,
		h.UserID, h.DailyGoal, h.CurrentCount, h.LastResetDate,
		fmtNullTime(h.NextRemindAt), now, now,
	)
	if err != nil {
		return fmt.Errorf("upsert hydration: %w", err)
	}
	if h.ID == 0 {
		h.ID, _ = res.LastInsertId()
	}
	return nil
}

func (r *hydrationRepository) FindByUserID(ctx context.Context, userID int64) (*domain.HydrationHabit, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, daily_goal, current_count, last_reset_date, next_remind_at, created_at, updated_at
		 FROM hydration WHERE user_id = ?`, userID)
	return scanHydration(row)
}

// IncrementAndGet atomically increments current_count and returns (newCount, goal).
// Since the DB is single-writer, the UPDATE + SELECT pair is effectively atomic.
func (r *hydrationRepository) IncrementAndGet(ctx context.Context, userID int64) (int, int, error) {
	_, err := r.db.ExecContext(ctx,
		`UPDATE hydration SET current_count = current_count + 1, updated_at = ? WHERE user_id = ?`,
		fmtTime(time.Now().UTC()), userID,
	)
	if err != nil {
		return 0, 0, fmt.Errorf("increment hydration: %w", err)
	}
	var count, goal int
	err = r.db.QueryRowContext(ctx,
		`SELECT current_count, daily_goal FROM hydration WHERE user_id = ?`, userID,
	).Scan(&count, &goal)
	if err != nil {
		return 0, 0, fmt.Errorf("read hydration count: %w", err)
	}
	return count, goal, nil
}

func (r *hydrationRepository) ResetIfNewDay(ctx context.Context, userID int64, today string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE hydration SET current_count = 0, last_reset_date = ?, updated_at = ?
		 WHERE user_id = ? AND last_reset_date != ?`,
		today, fmtTime(time.Now().UTC()), userID, today,
	)
	return err
}

func (r *hydrationRepository) SetNextRemindAt(ctx context.Context, userID int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE hydration SET next_remind_at = ?, updated_at = ? WHERE user_id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), userID,
	)
	return err
}

func (r *hydrationRepository) FindDueReminders(ctx context.Context, now time.Time) ([]*domain.HydrationHabit, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, daily_goal, current_count, last_reset_date, next_remind_at, created_at, updated_at
		 FROM hydration WHERE next_remind_at IS NOT NULL AND next_remind_at <= ?`,
		fmtTime(now.UTC()),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.HydrationHabit
	for rows.Next() {
		h, err := scanHydrationRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// scanHydration scans a single *sql.Row.
func scanHydration(row *sql.Row) (*domain.HydrationHabit, error) {
	h := &domain.HydrationHabit{}
	err := row.Scan(
		&h.ID, &h.UserID, &h.DailyGoal, &h.CurrentCount,
		&h.LastResetDate, &h.NextRemindAt, &h.CreatedAt, &h.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan hydration: %w", err)
	}
	return h, nil
}

// scanHydrationRow scans from *sql.Rows (multi-row query).
func scanHydrationRow(rows *sql.Rows) (*domain.HydrationHabit, error) {
	h := &domain.HydrationHabit{}
	err := rows.Scan(
		&h.ID, &h.UserID, &h.DailyGoal, &h.CurrentCount,
		&h.LastResetDate, &h.NextRemindAt, &h.CreatedAt, &h.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan hydration row: %w", err)
	}
	return h, nil
}
