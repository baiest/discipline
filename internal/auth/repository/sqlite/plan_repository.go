package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/repository"
)

type planRepository struct {
	db *sql.DB
}

// NewPlanRepository creates a new SQLite-backed PlanRepository.
func NewPlanRepository(db *sql.DB) repository.PlanRepository {
	return &planRepository{db: db}
}

func (r *planRepository) FindAll(ctx context.Context) ([]*domain.Plan, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, slug, name, max_tasks, max_habits, max_pomodoros, price_monthly, is_active, created_at, updated_at
		 FROM plans WHERE is_active = 1 ORDER BY price_monthly ASC`)
	if err != nil {
		return nil, fmt.Errorf("query plans: %w", err)
	}
	defer rows.Close()

	var plans []*domain.Plan
	for rows.Next() {
		p := &domain.Plan{}
		if err := rows.Scan(
			&p.ID, &p.Slug, &p.Name, &p.MaxTasks, &p.MaxHabits,
			&p.MaxPomodoros, &p.PriceMonthly, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan plan: %w", err)
		}
		plans = append(plans, p)
	}
	return plans, rows.Err()
}

func (r *planRepository) FindByID(ctx context.Context, id int64) (*domain.Plan, error) {
	return r.scanOne(ctx,
		`SELECT id, slug, name, max_tasks, max_habits, max_pomodoros, price_monthly, is_active, created_at, updated_at
		 FROM plans WHERE id = ?`, id)
}

func (r *planRepository) FindBySlug(ctx context.Context, slug string) (*domain.Plan, error) {
	return r.scanOne(ctx,
		`SELECT id, slug, name, max_tasks, max_habits, max_pomodoros, price_monthly, is_active, created_at, updated_at
		 FROM plans WHERE slug = ?`, slug)
}

func (r *planRepository) Create(ctx context.Context, plan *domain.Plan) error {
	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO plans (slug, name, max_tasks, max_habits, max_pomodoros, price_monthly, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		plan.Slug, plan.Name, plan.MaxTasks, plan.MaxHabits,
		plan.MaxPomodoros, plan.PriceMonthly, plan.IsActive, now, now,
	)
	if err != nil {
		return fmt.Errorf("insert plan: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	plan.ID = id
	plan.CreatedAt = now
	plan.UpdatedAt = now
	return nil
}

func (r *planRepository) Update(ctx context.Context, plan *domain.Plan) error {
	plan.UpdatedAt = time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE plans SET name = ?, max_tasks = ?, max_habits = ?, max_pomodoros = ?, price_monthly = ?, is_active = ?, updated_at = ?
		 WHERE id = ?`,
		plan.Name, plan.MaxTasks, plan.MaxHabits, plan.MaxPomodoros,
		plan.PriceMonthly, plan.IsActive, plan.UpdatedAt, plan.ID,
	)
	if err != nil {
		return fmt.Errorf("update plan: %w", err)
	}
	return nil
}

func (r *planRepository) scanOne(ctx context.Context, query string, args ...any) (*domain.Plan, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	p := &domain.Plan{}
	err := row.Scan(
		&p.ID, &p.Slug, &p.Name, &p.MaxTasks, &p.MaxHabits,
		&p.MaxPomodoros, &p.PriceMonthly, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan plan: %w", err)
	}
	return p, nil
}
