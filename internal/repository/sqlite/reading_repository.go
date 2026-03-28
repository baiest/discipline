package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

type readingSessionRepository struct {
	db *sql.DB
}

// NewReadingSessionRepository returns a SQLite-backed ReadingSessionRepository.
func NewReadingSessionRepository(db *sql.DB) *readingSessionRepository {
	return &readingSessionRepository{db: db}
}

const readingCols = `id, user_id, name, reading_time, duration_minutes, enabled,
	next_remind_at, last_reminded_at, reading_started_at, last_completed_at,
	created_at, updated_at`

func (r *readingSessionRepository) Create(ctx context.Context, s *domain.ReadingSession) error {
	now := fmtTime(time.Now().UTC())
	enabled := 0
	if s.Enabled {
		enabled = 1
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO reading_sessions
		   (user_id, name, reading_time, duration_minutes, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		s.UserID, s.Name, s.ReadingTime, s.DurationMinutes, enabled, now, now,
	)
	if err != nil {
		return fmt.Errorf("create reading session: %w", err)
	}
	s.ID, _ = res.LastInsertId()
	return nil
}

func (r *readingSessionRepository) FindByID(ctx context.Context, id int64) (*domain.ReadingSession, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+readingCols+` FROM reading_sessions WHERE id = ?`, id)
	return scanReadingSession(row)
}

func (r *readingSessionRepository) FindByUserAndName(ctx context.Context, userID int64, name string) (*domain.ReadingSession, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+readingCols+` FROM reading_sessions WHERE user_id = ? AND name = ?`, userID, name)
	return scanReadingSession(row)
}

func (r *readingSessionRepository) FindByUserID(ctx context.Context, userID int64) ([]*domain.ReadingSession, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+readingCols+` FROM reading_sessions WHERE user_id = ? ORDER BY reading_time`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReadingSessions(rows)
}

func (r *readingSessionRepository) FindAllEnabled(ctx context.Context) ([]*domain.ReadingSession, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+readingCols+` FROM reading_sessions WHERE enabled = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReadingSessions(rows)
}

func (r *readingSessionRepository) Update(ctx context.Context, s *domain.ReadingSession) error {
	enabled := 0
	if s.Enabled {
		enabled = 1
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE reading_sessions
		 SET reading_time = ?, duration_minutes = ?, enabled = ?, updated_at = ?
		 WHERE id = ? AND user_id = ?`,
		s.ReadingTime, s.DurationMinutes, enabled, fmtTime(time.Now().UTC()), s.ID, s.UserID,
	)
	return err
}

func (r *readingSessionRepository) Delete(ctx context.Context, id, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM reading_sessions WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

func (r *readingSessionRepository) MarkReminded(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE reading_sessions
		 SET last_reminded_at = ?, next_remind_at = NULL, updated_at = ?
		 WHERE id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), id,
	)
	return err
}

func (r *readingSessionRepository) SetNextRemindAt(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE reading_sessions SET next_remind_at = ?, updated_at = ? WHERE id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), id,
	)
	return err
}

func (r *readingSessionRepository) MarkStarted(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE reading_sessions SET reading_started_at = ?, updated_at = ? WHERE id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), id,
	)
	return err
}

func (r *readingSessionRepository) MarkCompleted(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE reading_sessions
		 SET reading_started_at = NULL, last_completed_at = ?, updated_at = ?
		 WHERE id = ?`,
		fmtTime(at.UTC()), fmtTime(time.Now().UTC()), id,
	)
	return err
}

func (r *readingSessionRepository) UpdateEnabled(ctx context.Context, id, userID int64, enabled bool) error {
	v := 0
	if enabled {
		v = 1
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE reading_sessions SET enabled = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		v, fmtTime(time.Now().UTC()), id, userID,
	)
	return err
}

func scanReadingSession(row *sql.Row) (*domain.ReadingSession, error) {
	s := &domain.ReadingSession{}
	var enabled int
	err := row.Scan(
		&s.ID, &s.UserID, &s.Name, &s.ReadingTime, &s.DurationMinutes, &enabled,
		&s.NextRemindAt, &s.LastRemindedAt, &s.ReadingStartedAt, &s.LastCompletedAt,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan reading session: %w", err)
	}
	s.Enabled = enabled != 0
	return s, nil
}

func scanReadingSessions(rows *sql.Rows) ([]*domain.ReadingSession, error) {
	var out []*domain.ReadingSession
	for rows.Next() {
		s := &domain.ReadingSession{}
		var enabled int
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.Name, &s.ReadingTime, &s.DurationMinutes, &enabled,
			&s.NextRemindAt, &s.LastRemindedAt, &s.ReadingStartedAt, &s.LastCompletedAt,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan reading sessions: %w", err)
		}
		s.Enabled = enabled != 0
		out = append(out, s)
	}
	return out, rows.Err()
}
