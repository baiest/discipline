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
		return nil, fmt.Errorf("you already have an active pomodoro session (pomodoro %d/%d). Complete it first",
			existing.CurrentPomodoro, existing.TotalPomodoros)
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
		Phase:           domain.PomodoroFocus,
		PhaseStartedAt:  now,
		ChatID:          chatID,
	}
	if err := s.repo.Create(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *pomodoroService) CompleteFocus(ctx context.Context, sessionID, userID int64) (*domain.PomodoroSession, error) {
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
	if session.Phase != domain.PomodoroFocus {
		return nil, fmt.Errorf("session is not in focus phase")
	}

	// Award points for the completed focus block.
	if err := s.points.AwardPoints(ctx, userID, pomodoroPoints,
		fmt.Sprintf("Pomodoro %d/%d completed", session.CurrentPomodoro, session.TotalPomodoros)); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if session.CurrentPomodoro >= session.TotalPomodoros {
		session.Phase = domain.PomodoroDone
	} else {
		session.Phase = domain.PomodoroBreak
	}
	session.PhaseStartedAt = now

	if err := s.repo.Update(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *pomodoroService) AdvanceFromBreak(ctx context.Context, sessionID int64) (*domain.PomodoroSession, error) {
	session, err := s.repo.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, fmt.Errorf("pomodoro session not found")
	}
	if session.Phase != domain.PomodoroBreak {
		return nil, fmt.Errorf("session is not in break phase")
	}

	now := time.Now().UTC()
	session.CurrentPomodoro++
	session.Phase = domain.PomodoroFocus
	session.PhaseStartedAt = now

	if err := s.repo.Update(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *pomodoroService) FindActiveSession(ctx context.Context, userID int64) (*domain.PomodoroSession, error) {
	return s.repo.FindActiveByUserID(ctx, userID)
}

func (s *pomodoroService) FindBreaksEndedBefore(ctx context.Context, before time.Time) ([]*domain.PomodoroSession, error) {
	return s.repo.FindBreaksEndedBefore(ctx, before)
}

func (s *pomodoroService) SetMessageID(ctx context.Context, sessionID int64, messageID int) error {
	session, err := s.repo.FindByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if session == nil {
		return nil
	}
	session.MessageID = messageID
	return s.repo.Update(ctx, session)
}
