package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/repository"
)

type roleRepository struct {
	db *sql.DB
}

// NewRoleRepository creates a new SQLite-backed RoleRepository.
func NewRoleRepository(db *sql.DB) repository.RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) FindByID(ctx context.Context, id int64) (*domain.Role, error) {
	return r.scanOne(ctx, `SELECT id, slug, name, created_at FROM roles WHERE id = ?`, id)
}

func (r *roleRepository) FindBySlug(ctx context.Context, slug string) (*domain.Role, error) {
	return r.scanOne(ctx, `SELECT id, slug, name, created_at FROM roles WHERE slug = ?`, slug)
}

func (r *roleRepository) FindAll(ctx context.Context) ([]*domain.Role, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, slug, name, created_at FROM roles ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query roles: %w", err)
	}
	defer rows.Close()

	var roles []*domain.Role
	for rows.Next() {
		role := &domain.Role{}
		if err := rows.Scan(&role.ID, &role.Slug, &role.Name, &role.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *roleRepository) Create(ctx context.Context, role *domain.Role) error {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO roles (slug, name) VALUES (?, ?)`,
		role.Slug, role.Name)
	if err != nil {
		return fmt.Errorf("insert role: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	role.ID = id
	return nil
}

func (r *roleRepository) scanOne(ctx context.Context, query string, args ...any) (*domain.Role, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	role := &domain.Role{}
	err := row.Scan(&role.ID, &role.Slug, &role.Name, &role.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan role: %w", err)
	}
	return role, nil
}
