package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

type progressRepository struct{ db *sql.DB }

// NewProgressRepository returns a SQLite-backed ProgressRepository.
func NewProgressRepository(db *sql.DB) *progressRepository { return &progressRepository{db: db} }

func (r *progressRepository) Create(ctx context.Context, p *domain.Progress) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO progress (user_id, task_id, description, points, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		p.UserID, p.TaskID, p.Description, p.Points, fmtTime(p.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("create progress: %w", err)
	}
	p.ID, _ = res.LastInsertId()
	return nil
}

func (r *progressRepository) FindByUserID(ctx context.Context, userID int64) ([]*domain.Progress, error) {
	return r.query(ctx,
		`SELECT id, user_id, task_id, description, points, created_at
		 FROM progress WHERE user_id = ? ORDER BY created_at DESC`, userID)
}

func (r *progressRepository) FindByUserIDSince(ctx context.Context, userID int64, since time.Time) ([]*domain.Progress, error) {
	return r.query(ctx,
		`SELECT id, user_id, task_id, description, points, created_at
		 FROM progress WHERE user_id = ? AND created_at >= ? ORDER BY created_at DESC`, userID, fmtTime(since))
}

func (r *progressRepository) SumPointsByUserIDSince(ctx context.Context, userID int64, since time.Time) (int, error) {
	var total sql.NullInt64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(points), 0) FROM progress WHERE user_id = ? AND created_at >= ?`,
		userID, fmtTime(since),
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum points: %w", err)
	}
	return int(total.Int64), nil
}

func (r *progressRepository) FindUsersWithTaskCompletionSince(ctx context.Context, since time.Time) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT DISTINCT user_id FROM progress WHERE task_id IS NOT NULL AND created_at >= ?`,
		fmtTime(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *progressRepository) CountTaskCompletionsByUserSince(ctx context.Context, since time.Time) (map[int64]int, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT user_id, COUNT(*) FROM progress WHERE task_id IS NOT NULL AND created_at >= ? GROUP BY user_id`,
		fmtTime(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[int64]int{}
	for rows.Next() {
		var userID int64
		var count int
		if err := rows.Scan(&userID, &count); err != nil {
			return nil, err
		}
		counts[userID] = count
	}
	return counts, rows.Err()
}

func (r *progressRepository) query(ctx context.Context, q string, args ...any) ([]*domain.Progress, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*domain.Progress
	for rows.Next() {
		p := &domain.Progress{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.TaskID, &p.Description, &p.Points, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan progress: %w", err)
		}
		entries = append(entries, p)
	}
	return entries, rows.Err()
}
