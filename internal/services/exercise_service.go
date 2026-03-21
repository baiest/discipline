package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

type exerciseService struct {
	repo repository.ExerciseSessionRepository
}

// NewExerciseService creates an ExerciseService backed by the given repository.
func NewExerciseService(repo repository.ExerciseSessionRepository) ExerciseService {
	return &exerciseService{repo: repo}
}

func (s *exerciseService) AddSession(ctx context.Context, userID int64, name, timeHHMM string, durationMinutes int) error {
	if durationMinutes < 1 || durationMinutes > 480 {
		return fmt.Errorf("duration must be between 1 and 480 minutes")
	}
	existing, err := s.repo.FindByUserAndName(ctx, userID, name)
	if err != nil {
		return err
	}
	if existing != nil {
		existing.ExerciseTime = timeHHMM
		existing.DurationMinutes = durationMinutes
		existing.Enabled = true
		return s.repo.Update(ctx, existing)
	}
	return s.repo.Create(ctx, &domain.ExerciseSession{
		UserID:          userID,
		Name:            name,
		ExerciseTime:    timeHHMM,
		DurationMinutes: durationMinutes,
		Enabled:         true,
	})
}

func (s *exerciseService) RemoveSession(ctx context.Context, userID int64, name string) error {
	session, err := s.repo.FindByUserAndName(ctx, userID, name)
	if err != nil {
		return err
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}
	return s.repo.Delete(ctx, session.ID, userID)
}

func (s *exerciseService) GetSession(ctx context.Context, userID int64, name string) (*domain.ExerciseSession, error) {
	return s.repo.FindByUserAndName(ctx, userID, name)
}

func (s *exerciseService) FindByID(ctx context.Context, sessionID int64) (*domain.ExerciseSession, error) {
	return s.repo.FindByID(ctx, sessionID)
}

func (s *exerciseService) ListSessions(ctx context.Context, userID int64) ([]*domain.ExerciseSession, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *exerciseService) FindAllEnabled(ctx context.Context) ([]*domain.ExerciseSession, error) {
	return s.repo.FindAllEnabled(ctx)
}

func (s *exerciseService) EnableSession(ctx context.Context, userID int64, name string) error {
	session, err := s.repo.FindByUserAndName(ctx, userID, name)
	if err != nil {
		return err
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}
	return s.repo.UpdateEnabled(ctx, session.ID, userID, true)
}

func (s *exerciseService) DisableSession(ctx context.Context, userID int64, name string) error {
	session, err := s.repo.FindByUserAndName(ctx, userID, name)
	if err != nil {
		return err
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}
	return s.repo.UpdateEnabled(ctx, session.ID, userID, false)
}

func (s *exerciseService) MarkReminded(ctx context.Context, sessionID int64) error {
	return s.repo.MarkReminded(ctx, sessionID, time.Now().UTC())
}

func (s *exerciseService) SnoozeReminder(ctx context.Context, sessionID int64, snoozeMinutes int) error {
	next := time.Now().UTC().Add(time.Duration(snoozeMinutes) * time.Minute)
	return s.repo.SetNextRemindAt(ctx, sessionID, next)
}

func (s *exerciseService) SetNextRemindAt(ctx context.Context, sessionID int64, at time.Time) error {
	return s.repo.SetNextRemindAt(ctx, sessionID, at)
}

func (s *exerciseService) StartSession(ctx context.Context, sessionID int64) error {
	return s.repo.MarkStarted(ctx, sessionID, time.Now().UTC())
}

func (s *exerciseService) CompleteSession(ctx context.Context, sessionID int64) error {
	return s.repo.MarkCompleted(ctx, sessionID, time.Now().UTC())
}
