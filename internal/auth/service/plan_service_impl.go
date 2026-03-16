package service

import (
	"context"
	"fmt"
	"time"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/repository"
)

type planService struct {
	plans         repository.PlanRepository
	subscriptions repository.SubscriptionRepository
	quotas        repository.QuotaRepository
	users         repository.AuthUserRepository
}

// NewPlanService creates a new PlanService.
func NewPlanService(
	plans repository.PlanRepository,
	subscriptions repository.SubscriptionRepository,
	quotas repository.QuotaRepository,
	users repository.AuthUserRepository,
) PlanService {
	return &planService{
		plans:         plans,
		subscriptions: subscriptions,
		quotas:        quotas,
		users:         users,
	}
}

func (s *planService) ListPlans(ctx context.Context) ([]*domain.Plan, error) {
	return s.plans.FindAll(ctx)
}

func (s *planService) GetPlan(ctx context.Context, planID int64) (*domain.Plan, error) {
	plan, err := s.plans.FindByID(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("find plan: %w", err)
	}
	if plan == nil {
		return nil, ErrPlanNotFound
	}
	return plan, nil
}

func (s *planService) Subscribe(ctx context.Context, userID, planID int64) (*domain.Subscription, error) {
	// Check plan exists.
	plan, err := s.plans.FindByID(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("find plan: %w", err)
	}
	if plan == nil {
		return nil, ErrPlanNotFound
	}

	// Check no active subscription.
	existing, err := s.subscriptions.FindActiveByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find active subscription: %w", err)
	}
	if existing != nil {
		return nil, ErrAlreadySubscribed
	}

	sub := &domain.Subscription{
		UserID:    userID,
		PlanID:    planID,
		Status:    domain.SubscriptionActive,
		StartDate: time.Now().UTC(),
	}

	if err := s.subscriptions.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("create subscription: %w", err)
	}

	// Update user's plan_id.
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if user != nil {
		user.PlanID = &planID
		if err := s.users.Update(ctx, user); err != nil {
			return nil, fmt.Errorf("update user plan: %w", err)
		}
	}

	return sub, nil
}

func (s *planService) CancelSubscription(ctx context.Context, userID int64) error {
	sub, err := s.subscriptions.FindActiveByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("find active subscription: %w", err)
	}
	if sub == nil {
		return ErrNoActiveSubscription
	}

	if err := s.subscriptions.Cancel(ctx, sub.ID); err != nil {
		return fmt.Errorf("cancel subscription: %w", err)
	}

	// Revert user to free plan.
	freePlan, err := s.plans.FindBySlug(ctx, "free")
	if err != nil {
		return fmt.Errorf("find free plan: %w", err)
	}
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if user != nil && freePlan != nil {
		user.PlanID = &freePlan.ID
		if err := s.users.Update(ctx, user); err != nil {
			return fmt.Errorf("revert user plan: %w", err)
		}
	}

	return nil
}

func (s *planService) GetActiveSubscription(ctx context.Context, userID int64) (*domain.Subscription, error) {
	return s.subscriptions.FindActiveByUserID(ctx, userID)
}

func (s *planService) CheckQuota(ctx context.Context, userID int64, resource string) error {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return ErrPlanNotFound
	}

	var plan *domain.Plan
	if user.PlanID != nil {
		plan, err = s.plans.FindByID(ctx, *user.PlanID)
		if err != nil {
			return fmt.Errorf("find plan: %w", err)
		}
	}
	if plan == nil {
		return nil // no plan = no limits
	}

	today := time.Now().UTC().Format("2006-01-02")
	usage, err := s.quotas.GetUsage(ctx, userID, today)
	if err != nil {
		return fmt.Errorf("get quota usage: %w", err)
	}

	switch resource {
	case "tasks":
		if plan.MaxTasks > 0 && usage.TaskCount >= plan.MaxTasks {
			return ErrQuotaExceeded
		}
	case "habits":
		if plan.MaxHabits > 0 && usage.HabitCount >= plan.MaxHabits {
			return ErrQuotaExceeded
		}
	case "pomodoros":
		if plan.MaxPomodoros > 0 && usage.PomodoroCount >= plan.MaxPomodoros {
			return ErrQuotaExceeded
		}
	}

	return nil
}

func (s *planService) IncrementUsage(ctx context.Context, userID int64, resource string) error {
	today := time.Now().UTC().Format("2006-01-02")

	switch resource {
	case "tasks":
		return s.quotas.IncrementTasks(ctx, userID, today)
	case "habits":
		return s.quotas.IncrementHabits(ctx, userID, today)
	case "pomodoros":
		return s.quotas.IncrementPomodoros(ctx, userID, today)
	default:
		return fmt.Errorf("unknown resource: %s", resource)
	}
}
