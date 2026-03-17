package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

type pomodoroRepository struct {
	db *sql.DB
}

// NewPomodoroRepository returns a SQLite-backed PomodoroRepository.
func NewPomodoroRepository(db *sql.DB) *pomodoroRepository {
	return &pomodoroRepository{db: db}
}

const pomodoroCols = `id, user_id, total_pomodoros, current_pomodoro, phase,
	phase_started_at, chat_id, message_id, created_at, updated_at`

func (r *pomodoroRepository) Create(ctx context.Context, s *domain.PomodoroSession) error {
	now := fmtTime(time.Now().UTC())
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO pomodoro_sessions
		   (user_id, total_pomodoros, current_pomodoro, phase, phase_started_at, chat_id, message_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.UserID, s.TotalPomodoros, s.CurrentPomodoro, string(s.Phase),
		fmtTime(s.PhaseStartedAt), s.ChatID, s.MessageID, now, now,
	)
	if err != nil {
		return fmt.Errorf("create pomodoro session: %w", err)
	}
	s.ID, _ = res.LastInsertId()
	return nil
}

func (r *pomodoroRepository) FindByID(ctx context.Context, id int64) (*domain.PomodoroSession, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+pomodoroCols+` FROM pomodoro_sessions WHERE id = ?`, id)
	return scanPomodoro(row)
}

func (r *pomodoroRepository) FindActiveByUserID(ctx context.Context, userID int64) (*domain.PomodoroSession, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+pomodoroCols+` FROM pomodoro_sessions
		 WHERE user_id = ? AND phase NOT IN ('done')
		 ORDER BY created_at DESC LIMIT 1`, userID)
	return scanPomodoro(row)
}

func (r *pomodoroRepository) Update(ctx context.Context, s *domain.PomodoroSession) error {
	s.UpdatedAt = time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE pomodoro_sessions
		 SET current_pomodoro = ?, phase = ?, phase_started_at = ?, message_id = ?, updated_at = ?
		 WHERE id = ?`,
		s.CurrentPomodoro, string(s.Phase), fmtTime(s.PhaseStartedAt),
		s.MessageID, fmtTime(s.UpdatedAt), s.ID,
	)
	if err != nil {
		return fmt.Errorf("update pomodoro session: %w", err)
	}
	return nil
}

func (r *pomodoroRepository) FindBreaksEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+pomodoroCols+` FROM pomodoro_sessions
		 WHERE phase = 'break' AND phase_started_at <= ?`,
		fmtTime(before.UTC()),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.PomodoroSession
	for rows.Next() {
		s, err := scanPomodoroRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *pomodoroRepository) FindFocusEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+pomodoroCols+` FROM pomodoro_sessions
		 WHERE phase = 'focus' AND phase_started_at <= ?`,
		fmtTime(before.UTC()),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.PomodoroSession
	for rows.Next() {
		s, err := scanPomodoroRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// scanPomodoro scans a single *sql.Row.
func scanPomodoro(row *sql.Row) (*domain.PomodoroSession, error) {
	s := &domain.PomodoroSession{}
	var phase string
	err := row.Scan(
		&s.ID, &s.UserID, &s.TotalPomodoros, &s.CurrentPomodoro, &phase,
		&s.PhaseStartedAt, &s.ChatID, &s.MessageID, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan pomodoro: %w", err)
	}
	s.Phase = domain.PomodoroPhase(phase)
	return s, nil
}

// scanPomodoroRow scans from *sql.Rows (multi-row query).
func scanPomodoroRow(rows *sql.Rows) (*domain.PomodoroSession, error) {
	s := &domain.PomodoroSession{}
	var phase string
	err := rows.Scan(
		&s.ID, &s.UserID, &s.TotalPomodoros, &s.CurrentPomodoro, &phase,
		&s.PhaseStartedAt, &s.ChatID, &s.MessageID, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan pomodoro row: %w", err)
	}
	s.Phase = domain.PomodoroPhase(phase)
	return s, nil
}
