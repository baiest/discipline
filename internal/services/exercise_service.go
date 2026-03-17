package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

type exerciseService struct {
	repo repository.ExerciseHabitRepository
}

// NewExerciseService creates an ExerciseService backed by the given repository.
func NewExerciseService(repo repository.ExerciseHabitRepository) ExerciseService {
	return &exerciseService{repo: repo}
}

func (s *exerciseService) SetSchedule(ctx context.Context, userID int64, timeHHMM string, durationMinutes int) error {
	if durationMinutes < 1 || durationMinutes > 480 {
		return fmt.Errorf("duration must be between 1 and 480 minutes")
	}
	e := &domain.ExerciseHabit{
		UserID:          userID,
		ExerciseTime:    timeHHMM,
		DurationMinutes: durationMinutes,
		Enabled:         true,
	}
	return s.repo.Upsert(ctx, e)
}

func (s *exerciseService) GetHabit(ctx context.Context, userID int64) (*domain.ExerciseHabit, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *exerciseService) FindAllEnabled(ctx context.Context) ([]*domain.ExerciseHabit, error) {
	return s.repo.FindAllEnabled(ctx)
}

func (s *exerciseService) MarkReminded(ctx context.Context, userID int64) error {
	return s.repo.MarkReminded(ctx, userID, time.Now().UTC())
}

func (s *exerciseService) SnoozeReminder(ctx context.Context, userID int64, snoozeMinutes int) error {
	next := time.Now().UTC().Add(time.Duration(snoozeMinutes) * time.Minute)
	return s.repo.SetNextRemindAt(ctx, userID, next)
}

func (s *exerciseService) StartSession(ctx context.Context, userID int64) error {
	return s.repo.MarkStarted(ctx, userID, time.Now().UTC())
}

func (s *exerciseService) FindStartedBefore(ctx context.Context, before time.Time) ([]*domain.ExerciseHabit, error) {
	return s.repo.FindStartedBefore(ctx, before)
}

func (s *exerciseService) CompleteSession(ctx context.Context, userID int64) error {
	return s.repo.MarkCompleted(ctx, userID, time.Now().UTC())
}

func (s *exerciseService) DisableHabit(ctx context.Context, userID int64) error {
	return s.repo.UpdateEnabled(ctx, userID, false)
}
