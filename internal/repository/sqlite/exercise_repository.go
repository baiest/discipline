package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

type exerciseHabitRepository struct {
	db *sql.DB
}

// NewExerciseHabitRepository returns a SQLite-backed ExerciseHabitRepository.
func NewExerciseHabitRepository(db *sql.DB) *exerciseHabitRepository {
	return &exerciseHabitRepository{db: db}
}

const exerciseCols = `id, user_id, exercise_time, duration_minutes, enabled,
	next_remind_at, last_reminded_at, exercise_started_at, last_completed_at,
	created_at, updated_at`

func (r *exerciseHabitRepository) Upsert(ctx context.Context, e *domain.ExerciseHabit) error {
	now := fmtTime(time.Now().UTC())
	enabled := 0
	if e.Enabled {
		enabled = 1
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO exercise_habits
		   (user_id, exercise_time, duration_minutes, enabled, next_remind_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   exercise_time    = excluded.exercise_time,
		   duration_minutes = excluded.duration_minutes,
		   enabled          = excluded.enabled,
		   next_remind_at   = excluded.next_remind_at,
		   updated_at       = excluded.updated_at`,
		e.UserID, e.ExerciseTime, e.DurationMinutes, enabled,
		fmtNullTime(e.NextRemindAt), now, now,
	)
	if err != nil {
		return fmt.Errorf("upsert exercise habit: %w", err)
	}
	if e.ID == 0 {
		e.ID, _ = res.LastInsertId()
	}
	return nil
}

func (r *exerciseHabitRepository) FindByUserID(ctx context.Context, userID int64) (*domain.ExerciseHabit, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+exerciseCols+` FROM exercise_habits WHERE user_id = ?`, userID)
	return scanExercise(row)
}

func (r *exerciseHabitRepository) FindAllEnabled(ctx context.Context) ([]*domain.ExerciseHabit, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+exerciseCols+` FROM exercise_habits WHERE enabled = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.ExerciseHabit
	for rows.Next() {
		e, err := scanExerciseRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *exerciseHabitRepository) MarkReminded(ctx context.Context, userID int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_habits
		 SET last_reminded_at = ?, next_remind_at = NULL, updated_at = ?
		 WHERE user_id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), userID,
	)
	return err
}

func (r *exerciseHabitRepository) SetNextRemindAt(ctx context.Context, userID int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_habits SET next_remind_at = ?, updated_at = ? WHERE user_id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), userID,
	)
	return err
}

func (r *exerciseHabitRepository) MarkStarted(ctx context.Context, userID int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_habits SET exercise_started_at = ?, updated_at = ? WHERE user_id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), userID,
	)
	return err
}

func (r *exerciseHabitRepository) MarkCompleted(ctx context.Context, userID int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_habits
		 SET exercise_started_at = NULL, last_completed_at = ?, updated_at = ?
		 WHERE user_id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), userID,
	)
	return err
}

func (r *exerciseHabitRepository) UpdateEnabled(ctx context.Context, userID int64, enabled bool) error {
	v := 0
	if enabled {
		v = 1
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_habits SET enabled = ?, updated_at = ? WHERE user_id = ?`,
		v, fmtTime(time.Now().UTC()), userID,
	)
	return err
}

func (r *exerciseHabitRepository) FindStartedBefore(ctx context.Context, before time.Time) ([]*domain.ExerciseHabit, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+exerciseCols+` FROM exercise_habits
		 WHERE exercise_started_at IS NOT NULL AND exercise_started_at <= ?`,
		fmtTime(before.UTC()),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.ExerciseHabit
	for rows.Next() {
		e, err := scanExerciseRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// scanExercise scans a single *sql.Row.
func scanExercise(row *sql.Row) (*domain.ExerciseHabit, error) {
	e := &domain.ExerciseHabit{}
	var enabled int
	err := row.Scan(
		&e.ID, &e.UserID, &e.ExerciseTime, &e.DurationMinutes, &enabled,
		&e.NextRemindAt, &e.LastRemindedAt, &e.ExerciseStartedAt, &e.LastCompletedAt,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan exercise: %w", err)
	}
	e.Enabled = enabled != 0
	return e, nil
}

// scanExerciseRow scans from *sql.Rows (multi-row query).
func scanExerciseRow(rows *sql.Rows) (*domain.ExerciseHabit, error) {
	e := &domain.ExerciseHabit{}
	var enabled int
	err := rows.Scan(
		&e.ID, &e.UserID, &e.ExerciseTime, &e.DurationMinutes, &enabled,
		&e.NextRemindAt, &e.LastRemindedAt, &e.ExerciseStartedAt, &e.LastCompletedAt,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan exercise row: %w", err)
	}
	e.Enabled = enabled != 0
	return e, nil
}
