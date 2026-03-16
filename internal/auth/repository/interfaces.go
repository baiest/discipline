package repository

import (
	"context"

	domain "github.com/baiest/discipline/internal/auth/domain"
)

// AuthUserRepository defines persistence for auth users.
type AuthUserRepository interface {
	// Create inserts a new user and sets its ID.
	Create(ctx context.Context, user *domain.AuthUser) error
	// FindByID returns the user or nil if not found.
	FindByID(ctx context.Context, id int64) (*domain.AuthUser, error)
	// FindByEmail returns the user or nil if not found.
	FindByEmail(ctx context.Context, email string) (*domain.AuthUser, error)
	// FindByTelegramID returns the user linked to a Telegram account, or nil.
	FindByTelegramID(ctx context.Context, telegramID int64) (*domain.AuthUser, error)
	// Update persists mutable fields (first_name, last_name, role_id, plan_id, is_active).
	Update(ctx context.Context, user *domain.AuthUser) error
	// Deactivate sets is_active = false.
	Deactivate(ctx context.Context, id int64) error
}

// PlanRepository defines persistence for subscription plans.
type PlanRepository interface {
	// FindAll returns all active plans.
	FindAll(ctx context.Context) ([]*domain.Plan, error)
	// FindByID returns the plan or nil.
	FindByID(ctx context.Context, id int64) (*domain.Plan, error)
	// FindBySlug returns the plan matching the slug, or nil.
	FindBySlug(ctx context.Context, slug string) (*domain.Plan, error)
	// Create inserts a new plan and sets its ID.
	Create(ctx context.Context, plan *domain.Plan) error
	// Update persists mutable fields.
	Update(ctx context.Context, plan *domain.Plan) error
}

// SubscriptionRepository manages user ↔ plan bindings.
type SubscriptionRepository interface {
	// Create inserts a new subscription.
	Create(ctx context.Context, sub *domain.Subscription) error
	// FindActiveByUserID returns the user's current active subscription, or nil.
	FindActiveByUserID(ctx context.Context, userID int64) (*domain.Subscription, error)
	// Cancel sets status = cancelled and end_date = now.
	Cancel(ctx context.Context, id int64) error
}

// RoleRepository manages roles and their permissions.
type RoleRepository interface {
	FindByID(ctx context.Context, id int64) (*domain.Role, error)
	FindBySlug(ctx context.Context, slug string) (*domain.Role, error)
	FindAll(ctx context.Context) ([]*domain.Role, error)
	Create(ctx context.Context, role *domain.Role) error
}

// PermissionRepository manages permissions and role ↔ permission links.
type PermissionRepository interface {
	// FindByRoleID returns all permissions granted to a role.
	FindByRoleID(ctx context.Context, roleID int64) ([]*domain.Permission, error)
	// AssignToRole links a permission to a role (idempotent).
	AssignToRole(ctx context.Context, roleID, permissionID int64) error
	// RevokeFromRole removes the link.
	RevokeFromRole(ctx context.Context, roleID, permissionID int64) error
	// FindAll returns every registered permission.
	FindAll(ctx context.Context) ([]*domain.Permission, error)
	// Create inserts a new permission.
	Create(ctx context.Context, perm *domain.Permission) error
}

// QuotaRepository tracks daily resource consumption per user.
type QuotaRepository interface {
	// GetUsage returns today's quota usage for a user.
	GetUsage(ctx context.Context, userID int64, date string) (*domain.QuotaUsage, error)
	// IncrementTasks atomically adds 1 to the user's task count for the date.
	IncrementTasks(ctx context.Context, userID int64, date string) error
	// IncrementHabits atomically adds 1 to the user's habit count for the date.
	IncrementHabits(ctx context.Context, userID int64, date string) error
	// IncrementPomodoros atomically adds 1 to the user's pomodoro count for the date.
	IncrementPomodoros(ctx context.Context, userID int64, date string) error
}
