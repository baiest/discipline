package service

import (
	"context"
	"errors"

	domain "github.com/baiest/discipline/internal/auth/domain"
)

var (
	ErrPlanNotFound        = errors.New("plan not found")
	ErrAlreadySubscribed   = errors.New("user already has an active subscription")
	ErrQuotaExceeded       = errors.New("plan quota exceeded")
	ErrNoActiveSubscription = errors.New("no active subscription")
)

// PlanService manages subscription plans and quota enforcement.
type PlanService interface {
	// ListPlans returns all active plans.
	ListPlans(ctx context.Context) ([]*domain.Plan, error)

	// GetPlan returns a plan by ID.
	GetPlan(ctx context.Context, planID int64) (*domain.Plan, error)

	// Subscribe assigns a user to a plan. Returns ErrAlreadySubscribed if they
	// already have an active subscription (cancel first).
	Subscribe(ctx context.Context, userID, planID int64) (*domain.Subscription, error)

	// CancelSubscription ends the user's current subscription.
	CancelSubscription(ctx context.Context, userID int64) error

	// GetActiveSubscription returns the user's current subscription, or nil.
	GetActiveSubscription(ctx context.Context, userID int64) (*domain.Subscription, error)

	// CheckQuota verifies that the user hasn't exceeded a specific resource
	// limit for today. resource is one of: "tasks", "habits", "pomodoros".
	// Returns ErrQuotaExceeded if the limit is reached.
	CheckQuota(ctx context.Context, userID int64, resource string) error

	// IncrementUsage records one unit of resource consumption for today.
	IncrementUsage(ctx context.Context, userID int64, resource string) error
}
