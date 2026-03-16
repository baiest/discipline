package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/repository"
)

type userRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new SQLite-backed AuthUserRepository.
func NewUserRepository(db *sql.DB) repository.AuthUserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.AuthUser) error {
	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO auth_users (email, password_hash, first_name, last_name, telegram_id, role_id, plan_id, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		user.Email, user.PasswordHash, user.FirstName, user.LastName,
		user.TelegramID, user.RoleID, user.PlanID, user.IsActive, now, now,
	)
	if err != nil {
		return fmt.Errorf("insert auth_user: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	user.ID = id
	user.CreatedAt = now
	user.UpdatedAt = now
	return nil
}

const selectUser = `SELECT id, email, password_hash, first_name, last_name, telegram_id, role_id, plan_id, is_active, created_at, updated_at
	FROM auth_users`

func (r *userRepository) FindByID(ctx context.Context, id int64) (*domain.AuthUser, error) {
	return r.scanOne(ctx, selectUser+" WHERE id = ?", id)
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.AuthUser, error) {
	return r.scanOne(ctx, selectUser+" WHERE email = ?", email)
}

func (r *userRepository) FindByTelegramID(ctx context.Context, telegramID int64) (*domain.AuthUser, error) {
	return r.scanOne(ctx, selectUser+" WHERE telegram_id = ?", telegramID)
}

func (r *userRepository) Update(ctx context.Context, user *domain.AuthUser) error {
	user.UpdatedAt = time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET first_name = ?, last_name = ?, telegram_id = ?, role_id = ?, plan_id = ?, is_active = ?, updated_at = ?
		 WHERE id = ?`,
		user.FirstName, user.LastName, user.TelegramID, user.RoleID, user.PlanID, user.IsActive, user.UpdatedAt, user.ID,
	)
	if err != nil {
		return fmt.Errorf("update auth_user: %w", err)
	}
	return nil
}

func (r *userRepository) Deactivate(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET is_active = 0, updated_at = ? WHERE id = ?`,
		time.Now().UTC(), id,
	)
	if err != nil {
		return fmt.Errorf("deactivate auth_user: %w", err)
	}
	return nil
}

func (r *userRepository) scanOne(ctx context.Context, query string, args ...any) (*domain.AuthUser, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	u := &domain.AuthUser{}
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.TelegramID, &u.RoleID, &u.PlanID, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan auth_user: %w", err)
	}
	return u, nil
}
