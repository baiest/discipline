package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

type readingService struct {
	repo repository.ReadingSessionRepository
}

// NewReadingService creates a ReadingService backed by the given repository.
func NewReadingService(repo repository.ReadingSessionRepository) ReadingService {
	return &readingService{repo: repo}
}

func (s *readingService) AddSession(ctx context.Context, userID int64, name, timeHHMM string) error {
	existing, err := s.repo.FindByUserAndName(ctx, userID, name)
	if err != nil {
		return err
	}
	if existing != nil {
		existing.ReadingTime = timeHHMM
		existing.Enabled = true
		return s.repo.Update(ctx, existing)
	}
	return s.repo.Create(ctx, &domain.ReadingSession{
		UserID:          userID,
		Name:            name,
		ReadingTime:     timeHHMM,
		DurationMinutes: 30,
		Enabled:         true,
	})
}

func (s *readingService) RemoveSession(ctx context.Context, userID int64, name string) error {
	session, err := s.repo.FindByUserAndName(ctx, userID, name)
	if err != nil {
		return err
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}
	return s.repo.Delete(ctx, session.ID, userID)
}

func (s *readingService) GetSession(ctx context.Context, userID int64, name string) (*domain.ReadingSession, error) {
	return s.repo.FindByUserAndName(ctx, userID, name)
}

func (s *readingService) FindByID(ctx context.Context, sessionID int64) (*domain.ReadingSession, error) {
	return s.repo.FindByID(ctx, sessionID)
}

func (s *readingService) ListSessions(ctx context.Context, userID int64) ([]*domain.ReadingSession, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *readingService) FindAllEnabled(ctx context.Context) ([]*domain.ReadingSession, error) {
	return s.repo.FindAllEnabled(ctx)
}

func (s *readingService) EnableSession(ctx context.Context, userID int64, name string) error {
	session, err := s.repo.FindByUserAndName(ctx, userID, name)
	if err != nil {
		return err
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}
	return s.repo.UpdateEnabled(ctx, session.ID, userID, true)
}

func (s *readingService) DisableSession(ctx context.Context, userID int64, name string) error {
	session, err := s.repo.FindByUserAndName(ctx, userID, name)
	if err != nil {
		return err
	}
	if session == nil {
		return fmt.Errorf("session %q not found", name)
	}
	return s.repo.UpdateEnabled(ctx, session.ID, userID, false)
}

func (s *readingService) MarkReminded(ctx context.Context, sessionID int64) error {
	return s.repo.MarkReminded(ctx, sessionID, time.Now().UTC())
}

func (s *readingService) SnoozeReminder(ctx context.Context, sessionID int64, snoozeMinutes int) error {
	next := time.Now().UTC().Add(time.Duration(snoozeMinutes) * time.Minute)
	return s.repo.SetNextRemindAt(ctx, sessionID, next)
}

func (s *readingService) SetNextRemindAt(ctx context.Context, sessionID int64, at time.Time) error {
	return s.repo.SetNextRemindAt(ctx, sessionID, at)
}

func (s *readingService) StartSession(ctx context.Context, sessionID int64) error {
	return s.repo.MarkStarted(ctx, sessionID, time.Now().UTC())
}

func (s *readingService) CompleteSession(ctx context.Context, sessionID int64) error {
	return s.repo.MarkCompleted(ctx, sessionID, time.Now().UTC())
}
