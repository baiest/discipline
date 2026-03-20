package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

// hydrationIntervalMinutes returns the minutes between reminders for a given
// daily goal, spread across 16 waking hours. Range: 30 minutes to 2 hours.
func hydrationIntervalMinutes(goal int) int {
	if goal <= 0 {
		return 120
	}
	interval := (16 * 60) / goal
	if interval < 30 {
		return 30
	}
	if interval > 120 {
		return 120
	}
	return interval
}

type hydrationService struct {
	repo repository.HydrationRepository
}

// NewHydrationService creates a HydrationService backed by the given repository.
func NewHydrationService(repo repository.HydrationRepository) HydrationService {
	return &hydrationService{repo: repo}
}

func (s *hydrationService) SetGoal(ctx context.Context, userID int64, glassesPerDay int) error {
	if glassesPerDay < 1 || glassesPerDay > 50 {
		return fmt.Errorf("daily goal must be between 1 and 50 glasses")
	}
	now := time.Now().UTC()
	nextRemind := now.Add(time.Duration(hydrationIntervalMinutes(glassesPerDay)) * time.Minute)
	today := now.Format("2006-01-02")
	h := &domain.HydrationHabit{
		UserID:        userID,
		DailyGoal:     glassesPerDay,
		CurrentCount:  0,
		LastResetDate: today,
		NextRemindAt:  &nextRemind,
	}
	return s.repo.Upsert(ctx, h)
}

func (s *hydrationService) DrinkGlass(ctx context.Context, userID int64, today string) (int, int, bool, error) {
	// Lazy daily reset: if the stored date differs from today, reset first.
	if err := s.repo.ResetIfNewDay(ctx, userID, today); err != nil {
		return 0, 0, false, fmt.Errorf("hydration reset: %w", err)
	}

	current, goal, err := s.repo.IncrementAndGet(ctx, userID)
	if err != nil {
		return 0, 0, false, err
	}

	// Schedule the next reminder after drinking.
	interval := time.Duration(hydrationIntervalMinutes(goal)) * time.Minute
	next := time.Now().UTC().Add(interval)
	if err := s.repo.SetNextRemindAt(ctx, userID, next); err != nil {
		return 0, 0, false, err
	}

	return current, goal, current >= goal, nil
}

func (s *hydrationService) SnoozeReminder(ctx context.Context, userID int64, snoozeMinutes int) error {
	next := time.Now().UTC().Add(time.Duration(snoozeMinutes) * time.Minute)
	return s.repo.SetNextRemindAt(ctx, userID, next)
}

func (s *hydrationService) GetHabit(ctx context.Context, userID int64) (*domain.HydrationHabit, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *hydrationService) FindDueReminders(ctx context.Context) ([]*domain.HydrationHabit, error) {
	return s.repo.FindDueReminders(ctx, time.Now().UTC())
}

func (s *hydrationService) SetNextRemindAt(ctx context.Context, userID int64, at time.Time) error {
	return s.repo.SetNextRemindAt(ctx, userID, at)
}
