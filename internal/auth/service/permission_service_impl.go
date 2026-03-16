package service

import (
	"context"
	"fmt"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/repository"
)

type permissionService struct {
	users repository.AuthUserRepository
	roles repository.RoleRepository
	perms repository.PermissionRepository
}

// NewPermissionService creates a new PermissionService.
func NewPermissionService(
	users repository.AuthUserRepository,
	roles repository.RoleRepository,
	perms repository.PermissionRepository,
) PermissionService {
	return &permissionService{users: users, roles: roles, perms: perms}
}

func (s *permissionService) HasPermission(ctx context.Context, userID int64, permissionSlug string) (bool, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return false, ErrPermissionDenied
	}

	perms, err := s.perms.FindByRoleID(ctx, user.RoleID)
	if err != nil {
		return false, fmt.Errorf("find permissions: %w", err)
	}

	for _, p := range perms {
		if p.Slug == permissionSlug {
			return true, nil
		}
	}
	return false, nil
}

func (s *permissionService) GetUserPermissions(ctx context.Context, userID int64) ([]string, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return nil, ErrPermissionDenied
	}

	perms, err := s.perms.FindByRoleID(ctx, user.RoleID)
	if err != nil {
		return nil, fmt.Errorf("find permissions: %w", err)
	}

	slugs := make([]string, len(perms))
	for i, p := range perms {
		slugs[i] = p.Slug
	}
	return slugs, nil
}

func (s *permissionService) GetRole(ctx context.Context, roleID int64) (*domain.Role, error) {
	role, err := s.roles.FindByID(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("find role: %w", err)
	}
	if role == nil {
		return nil, ErrRoleNotFound
	}
	return role, nil
}

func (s *permissionService) ListRoles(ctx context.Context) ([]*domain.Role, error) {
	return s.roles.FindAll(ctx)
}

func (s *permissionService) AssignRole(ctx context.Context, userID, roleID int64) error {
	role, err := s.roles.FindByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("find role: %w", err)
	}
	if role == nil {
		return ErrRoleNotFound
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return ErrPermissionDenied
	}

	user.RoleID = roleID
	return s.users.Update(ctx, user)
}

func (s *permissionService) AssignPermissionToRole(ctx context.Context, roleID, permissionID int64) error {
	return s.perms.AssignToRole(ctx, roleID, permissionID)
}

func (s *permissionService) RevokePermissionFromRole(ctx context.Context, roleID, permissionID int64) error {
	return s.perms.RevokeFromRole(ctx, roleID, permissionID)
}
