package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

type exerciseSessionRepository struct {
	db *sql.DB
}

// NewExerciseSessionRepository returns a SQLite-backed ExerciseSessionRepository.
func NewExerciseSessionRepository(db *sql.DB) *exerciseSessionRepository {
	return &exerciseSessionRepository{db: db}
}

const exerciseCols = `id, user_id, name, exercise_time, duration_minutes, enabled,
	next_remind_at, last_reminded_at, exercise_started_at, last_completed_at,
	created_at, updated_at`

func (r *exerciseSessionRepository) Create(ctx context.Context, s *domain.ExerciseSession) error {
	now := fmtTime(time.Now().UTC())
	enabled := 0
	if s.Enabled {
		enabled = 1
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO exercise_sessions
		   (user_id, name, exercise_time, duration_minutes, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		s.UserID, s.Name, s.ExerciseTime, s.DurationMinutes, enabled, now, now,
	)
	if err != nil {
		return fmt.Errorf("create exercise session: %w", err)
	}
	s.ID, _ = res.LastInsertId()
	return nil
}

func (r *exerciseSessionRepository) FindByID(ctx context.Context, id int64) (*domain.ExerciseSession, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+exerciseCols+` FROM exercise_sessions WHERE id = ?`, id)
	return scanExerciseSession(row)
}

func (r *exerciseSessionRepository) FindByUserAndName(ctx context.Context, userID int64, name string) (*domain.ExerciseSession, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+exerciseCols+` FROM exercise_sessions WHERE user_id = ? AND name = ?`, userID, name)
	return scanExerciseSession(row)
}

func (r *exerciseSessionRepository) FindByUserID(ctx context.Context, userID int64) ([]*domain.ExerciseSession, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+exerciseCols+` FROM exercise_sessions WHERE user_id = ? ORDER BY exercise_time`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanExerciseSessions(rows)
}

func (r *exerciseSessionRepository) FindAllEnabled(ctx context.Context) ([]*domain.ExerciseSession, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+exerciseCols+` FROM exercise_sessions WHERE enabled = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanExerciseSessions(rows)
}

func (r *exerciseSessionRepository) Update(ctx context.Context, s *domain.ExerciseSession) error {
	enabled := 0
	if s.Enabled {
		enabled = 1
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_sessions
		 SET exercise_time = ?, duration_minutes = ?, enabled = ?, updated_at = ?
		 WHERE id = ? AND user_id = ?`,
		s.ExerciseTime, s.DurationMinutes, enabled, fmtTime(time.Now().UTC()), s.ID, s.UserID,
	)
	return err
}

func (r *exerciseSessionRepository) Delete(ctx context.Context, id, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM exercise_sessions WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

func (r *exerciseSessionRepository) MarkReminded(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_sessions
		 SET last_reminded_at = ?, next_remind_at = NULL, updated_at = ?
		 WHERE id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), id,
	)
	return err
}

func (r *exerciseSessionRepository) SetNextRemindAt(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_sessions SET next_remind_at = ?, updated_at = ? WHERE id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), id,
	)
	return err
}

func (r *exerciseSessionRepository) MarkStarted(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_sessions SET exercise_started_at = ?, updated_at = ? WHERE id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), id,
	)
	return err
}

func (r *exerciseSessionRepository) MarkCompleted(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_sessions
		 SET exercise_started_at = NULL, last_completed_at = ?, updated_at = ?
		 WHERE id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), id,
	)
	return err
}

func (r *exerciseSessionRepository) UpdateEnabled(ctx context.Context, id, userID int64, enabled bool) error {
	v := 0
	if enabled {
		v = 1
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE exercise_sessions SET enabled = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		v, fmtTime(time.Now().UTC()), id, userID,
	)
	return err
}

func scanExerciseSession(row *sql.Row) (*domain.ExerciseSession, error) {
	s := &domain.ExerciseSession{}
	var enabled int
	err := row.Scan(
		&s.ID, &s.UserID, &s.Name, &s.ExerciseTime, &s.DurationMinutes, &enabled,
		&s.NextRemindAt, &s.LastRemindedAt, &s.ExerciseStartedAt, &s.LastCompletedAt,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan exercise session: %w", err)
	}
	s.Enabled = enabled != 0
	return s, nil
}

func scanExerciseSessions(rows *sql.Rows) ([]*domain.ExerciseSession, error) {
	var out []*domain.ExerciseSession
	for rows.Next() {
		s := &domain.ExerciseSession{}
		var enabled int
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.Name, &s.ExerciseTime, &s.DurationMinutes, &enabled,
			&s.NextRemindAt, &s.LastRemindedAt, &s.ExerciseStartedAt, &s.LastCompletedAt,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan exercise sessions: %w", err)
		}
		s.Enabled = enabled != 0
		out = append(out, s)
	}
	return out, rows.Err()
}
