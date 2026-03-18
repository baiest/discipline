package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

const (
	pomodoroDuration = 25 // minutes per focus block
	pomodoroPoints   = 5  // points awarded per completed focus block
)

type pomodoroService struct {
	repo   repository.PomodoroRepository
	points PointsService
}

// NewPomodoroService creates a PomodoroService.
func NewPomodoroService(repo repository.PomodoroRepository, points PointsService) PomodoroService {
	return &pomodoroService{repo: repo, points: points}
}

func (s *pomodoroService) StartSession(ctx context.Context, userID, chatID int64, totalMinutes int) (*domain.PomodoroSession, error) {
	existing, err := s.repo.FindActiveByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		existing.Phase = domain.PomodoroWaiting
		existing.PhaseStartedAt = time.Now().UTC()
		existing.CurrentPomodoro = 1

		if err := s.repo.Update(ctx, existing); err != nil {
			return nil, err
		}

		return existing, nil
	}

	totalPomodoros := totalMinutes / pomodoroDuration
	if totalPomodoros < 1 {
		totalPomodoros = 1
	}

	now := time.Now().UTC()
	session := &domain.PomodoroSession{
		UserID:          userID,
		TotalPomodoros:  totalPomodoros,
		CurrentPomodoro: 1,
		Phase:           domain.PomodoroWaiting,
		PhaseStartedAt:  now,
		ChatID:          chatID,
	}
	if err := s.repo.Create(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *pomodoroService) StartFocus(ctx context.Context, sessionID, userID int64) (*domain.PomodoroSession, error) {
	session, err := s.repo.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, fmt.Errorf("pomodoro session not found")
	}
	if session.UserID != userID {
		return nil, fmt.Errorf("not your pomodoro session")
	}
	if session.Phase != domain.PomodoroWaiting {
		return nil, fmt.Errorf("session is not waiting to start")
	}

	session.Phase = domain.PomodoroFocus
	session.PhaseStartedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *pomodoroService) StartBreak(ctx context.Context, sessionID int64) (*domain.PomodoroSession, error) {
	session, err := s.repo.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, fmt.Errorf("pomodoro session not found")
	}

	session.Phase = domain.PomodoroBreak
	session.PhaseStartedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *pomodoroService) AdvanceToWaiting(ctx context.Context, sessionID int64) (*domain.PomodoroSession, error) {
	session, err := s.repo.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, fmt.Errorf("pomodoro session not found")
	}

	session.CurrentPomodoro++
	session.Phase = domain.PomodoroWaiting
	session.PhaseStartedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *pomodoroService) CompleteSession(ctx context.Context, sessionID int64) (*domain.PomodoroSession, error) {
	session, err := s.repo.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, fmt.Errorf("pomodoro session not found")
	}

	// Award all points at once at the end of the session.
	totalPoints := session.TotalPomodoros * pomodoroPoints
	if err := s.points.AwardPoints(ctx, session.UserID, totalPoints,
		fmt.Sprintf("Pomodoro session completed (%d blocks)", session.TotalPomodoros)); err != nil {
		return nil, err
	}

	session.Phase = domain.PomodoroDone
	session.PhaseStartedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *pomodoroService) FindActiveSession(ctx context.Context, userID int64) (*domain.PomodoroSession, error) {
	return s.repo.FindActiveByUserID(ctx, userID)
}

func (s *pomodoroService) FindFocusEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error) {
	return s.repo.FindFocusEndedBefore(ctx, before)
}

func (s *pomodoroService) FindBreaksEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error) {
	return s.repo.FindBreaksEndedBefore(ctx, before)
}
