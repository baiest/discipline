package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

type userService struct {
	users repository.UserRepository
}

// NewUserService creates a UserService backed by the given repository.
func NewUserService(users repository.UserRepository) UserService {
	return &userService{users: users}
}

func (s *userService) GetOrCreate(ctx context.Context, telegramID int64, username, firstName string) (*domain.User, error) {
	user, err := s.users.FindByTelegramID(ctx, telegramID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	if user != nil {
		// Keep display name in sync with Telegram profile.
		if user.Username != username || user.FirstName != firstName {
			user.Username = username
			user.FirstName = firstName
			if err := s.users.Update(ctx, user); err != nil {
				return nil, fmt.Errorf("update user profile: %w", err)
			}
		}
		return user, nil
	}

	now := time.Now()
	user = &domain.User{
		TelegramID: telegramID,
		Username:   username,
		FirstName:  firstName,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (s *userService) GetByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error) {
	return s.users.FindByTelegramID(ctx, telegramID)
}

func (s *userService) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	return s.users.FindByID(ctx, id)
}

func (s *userService) AllUsers(ctx context.Context) ([]*domain.User, error) {
	return s.users.FindAll(ctx)
}
