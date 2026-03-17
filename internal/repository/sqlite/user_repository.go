package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

type userRepository struct{ db *sql.DB }

// NewUserRepository returns a SQLite-backed UserRepository.
func NewUserRepository(db *sql.DB) *userRepository { return &userRepository{db: db} }

func (r *userRepository) FindByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, telegram_id, username, first_name, points, streak, auth_user_id, created_at, updated_at
		 FROM users WHERE telegram_id = ?`, telegramID)
	return scanUser(row)
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, telegram_id, username, first_name, points, streak, auth_user_id, created_at, updated_at
		 FROM users WHERE id = ?`, id)
	return scanUser(row)
}

func (r *userRepository) FindByAuthUserID(ctx context.Context, authUserID int64) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, telegram_id, username, first_name, points, streak, auth_user_id, created_at, updated_at
		 FROM users WHERE auth_user_id = ?`, authUserID)
	return scanUser(row)
}

func (r *userRepository) SetAuthUserID(ctx context.Context, userID, authUserID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET auth_user_id = ?, updated_at = ? WHERE id = ?`,
		authUserID, fmtTime(time.Now().UTC()), userID)
	return err
}

func (r *userRepository) Create(ctx context.Context, u *domain.User) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO users (telegram_id, username, first_name, points, streak, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		u.TelegramID, u.Username, u.FirstName, u.Points, u.Streak, fmtTime(u.CreatedAt), fmtTime(u.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	u.ID, _ = res.LastInsertId()
	return nil
}

func (r *userRepository) Update(ctx context.Context, u *domain.User) error {
	u.UpdatedAt = time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET username=?, first_name=?, points=?, streak=?, updated_at=? WHERE id=?`,
		u.Username, u.FirstName, u.Points, u.Streak, fmtTime(u.UpdatedAt), u.ID,
	)
	return err
}

// AddPoints atomically increments (positive delta) or decrements (negative
// delta) a user's point balance, flooring at 0. This is the H2 fix: a single
// UPDATE avoids the read-modify-write race.
func (r *userRepository) AddPoints(ctx context.Context, userID int64, delta int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users
		 SET points = MAX(0, points + ?), updated_at = ?
		 WHERE id = ?`,
		delta, fmtTime(time.Now().UTC()), userID,
	)
	if err != nil {
		return fmt.Errorf("add points user %d: %w", userID, err)
	}
	return nil
}

func (r *userRepository) IncrementStreak(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET streak = streak + 1, updated_at = ? WHERE id = ?`,
		fmtTime(time.Now().UTC()), userID)
	return err
}

func (r *userRepository) ResetStreak(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET streak = 0, updated_at = ? WHERE id = ?`,
		fmtTime(time.Now().UTC()), userID)
	return err
}

func (r *userRepository) FindAll(ctx context.Context) ([]*domain.User, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, telegram_id, username, first_name, points, streak, auth_user_id, created_at, updated_at
		 FROM users ORDER BY points DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// scanner is satisfied by both *sql.Row and *sql.Rows.
type scanner interface{ Scan(dest ...any) error }

func scanUser(s scanner) (*domain.User, error) {
	u := &domain.User{}
	err := s.Scan(&u.ID, &u.TelegramID, &u.Username, &u.FirstName,
		&u.Points, &u.Streak, &u.AuthUserID, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan user: %w", err)
	}
	return u, nil
}
