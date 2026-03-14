package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

type pointsService struct {
	users    repository.UserRepository
	progress repository.ProgressRepository
}

// NewPointsService creates a PointsService.
func NewPointsService(users repository.UserRepository, progress repository.ProgressRepository) PointsService {
	return &pointsService{users: users, progress: progress}
}

func (s *pointsService) AwardPoints(ctx context.Context, userID int64, points int, reason string) error {
	return s.adjustPoints(ctx, userID, points, reason)
}

func (s *pointsService) DeductPoints(ctx context.Context, userID int64, points int, reason string) error {
	return s.adjustPoints(ctx, userID, -points, reason)
}

// atomicAdder is satisfied by the SQLite userRepository (and any future
// implementation that supports atomic point adjustments).
type atomicAdder interface {
	AddPoints(ctx context.Context, userID int64, delta int) error
}

func (s *pointsService) adjustPoints(ctx context.Context, userID int64, delta int, reason string) error {
	// H2 fix: use a single atomic SQL UPDATE (MAX(0, points+delta)) instead of
	// the racy read-modify-write pattern.
	if adder, ok := s.users.(atomicAdder); ok {
		if err := adder.AddPoints(ctx, userID, delta); err != nil {
			return fmt.Errorf("add points: %w", err)
		}
	} else {
		// Fallback for repository implementations that don't support AddPoints.
		user, err := s.users.FindByID(ctx, userID)
		if err != nil {
			return fmt.Errorf("find user: %w", err)
		}
		if user == nil {
			return fmt.Errorf("user %d not found", userID)
		}
		user.Points += delta
		if user.Points < 0 {
			user.Points = 0
		}
		if err := s.users.Update(ctx, user); err != nil {
			return fmt.Errorf("update user points: %w", err)
		}
	}

	entry := &domain.Progress{
		UserID:      userID,
		Description: reason,
		Points:      delta,
		CreatedAt:   time.Now(),
	}
	return s.progress.Create(ctx, entry)
}
