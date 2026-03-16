package service

import (
	"context"
	"errors"

	domain "github.com/baiest/discipline/internal/auth/domain"
)

var (
	ErrRoleNotFound       = errors.New("role not found")
	ErrPermissionDenied   = errors.New("permission denied")
	ErrPermissionNotFound = errors.New("permission not found")
)

// PermissionService manages roles and permission checks.
type PermissionService interface {
	// HasPermission checks whether the user's role grants the given permission slug.
	HasPermission(ctx context.Context, userID int64, permissionSlug string) (bool, error)

	// GetUserPermissions returns all permission slugs for a user.
	GetUserPermissions(ctx context.Context, userID int64) ([]string, error)

	// GetRole returns a role by ID.
	GetRole(ctx context.Context, roleID int64) (*domain.Role, error)

	// ListRoles returns all roles.
	ListRoles(ctx context.Context) ([]*domain.Role, error)

	// AssignRole sets a user's role. Returns ErrRoleNotFound if invalid.
	AssignRole(ctx context.Context, userID, roleID int64) error

	// AssignPermissionToRole grants a permission to a role (idempotent).
	AssignPermissionToRole(ctx context.Context, roleID, permissionID int64) error

	// RevokePermissionFromRole removes a permission from a role.
	RevokePermissionFromRole(ctx context.Context, roleID, permissionID int64) error
}
