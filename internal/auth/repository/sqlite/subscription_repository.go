package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/repository"
)

type subscriptionRepository struct {
	db *sql.DB
}

// NewSubscriptionRepository creates a new SQLite-backed SubscriptionRepository.
func NewSubscriptionRepository(db *sql.DB) repository.SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (r *subscriptionRepository) Create(ctx context.Context, sub *domain.Subscription) error {
	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO subscriptions (user_id, plan_id, status, start_date, end_date, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sub.UserID, sub.PlanID, sub.Status, sub.StartDate, sub.EndDate, now, now,
	)
	if err != nil {
		return fmt.Errorf("insert subscription: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	sub.ID = id
	sub.CreatedAt = now
	sub.UpdatedAt = now
	return nil
}

func (r *subscriptionRepository) FindActiveByUserID(ctx context.Context, userID int64) (*domain.Subscription, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, plan_id, status, start_date, end_date, created_at, updated_at
		 FROM subscriptions WHERE user_id = ? AND status = 'active'
		 ORDER BY created_at DESC LIMIT 1`, userID)

	s := &domain.Subscription{}
	err := row.Scan(&s.ID, &s.UserID, &s.PlanID, &s.Status, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan subscription: %w", err)
	}
	return s, nil
}

func (r *subscriptionRepository) Cancel(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE subscriptions SET status = 'cancelled', end_date = ?, updated_at = ? WHERE id = ?`,
		now, now, id,
	)
	if err != nil {
		return fmt.Errorf("cancel subscription: %w", err)
	}
	return nil
}
