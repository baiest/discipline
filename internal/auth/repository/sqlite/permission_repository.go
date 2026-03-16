package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/repository"
)

type permissionRepository struct {
	db *sql.DB
}

// NewPermissionRepository creates a new SQLite-backed PermissionRepository.
func NewPermissionRepository(db *sql.DB) repository.PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) FindByRoleID(ctx context.Context, roleID int64) ([]*domain.Permission, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT p.id, p.slug, p.name
		 FROM permissions p
		 JOIN role_permissions rp ON rp.permission_id = p.id
		 WHERE rp.role_id = ?
		 ORDER BY p.slug`, roleID)
	if err != nil {
		return nil, fmt.Errorf("query permissions by role: %w", err)
	}
	defer rows.Close()

	var perms []*domain.Permission
	for rows.Next() {
		p := &domain.Permission{}
		if err := rows.Scan(&p.ID, &p.Slug, &p.Name); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		perms = append(perms, p)
	}
	return perms, rows.Err()
}

func (r *permissionRepository) AssignToRole(ctx context.Context, roleID, permissionID int64) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO role_permissions (role_id, permission_id) VALUES (?, ?)`,
		roleID, permissionID)
	if err != nil {
		return fmt.Errorf("assign permission to role: %w", err)
	}
	return nil
}

func (r *permissionRepository) RevokeFromRole(ctx context.Context, roleID, permissionID int64) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM role_permissions WHERE role_id = ? AND permission_id = ?`,
		roleID, permissionID)
	if err != nil {
		return fmt.Errorf("revoke permission from role: %w", err)
	}
	return nil
}

func (r *permissionRepository) FindAll(ctx context.Context) ([]*domain.Permission, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, slug, name FROM permissions ORDER BY slug`)
	if err != nil {
		return nil, fmt.Errorf("query all permissions: %w", err)
	}
	defer rows.Close()

	var perms []*domain.Permission
	for rows.Next() {
		p := &domain.Permission{}
		if err := rows.Scan(&p.ID, &p.Slug, &p.Name); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		perms = append(perms, p)
	}
	return perms, rows.Err()
}

func (r *permissionRepository) Create(ctx context.Context, perm *domain.Permission) error {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO permissions (slug, name) VALUES (?, ?)`,
		perm.Slug, perm.Name)
	if err != nil {
		return fmt.Errorf("insert permission: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	perm.ID = id
	return nil
}
