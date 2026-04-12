package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
	"github.com/baiest/discipline/internal/services"
	"github.com/stretchr/testify/require"
)

// atomicUserRepo implements both UserRepository and AddPoints (atomicAdder).
type atomicUserRepo struct {
	user      *domain.User
	pointsErr error
}

func (r *atomicUserRepo) FindByTelegramID(context.Context, int64) (*domain.User, error) { return r.user, nil }
func (r *atomicUserRepo) FindByID(context.Context, int64) (*domain.User, error)         { return r.user, nil }
func (r *atomicUserRepo) Create(context.Context, *domain.User) error                    { return nil }
func (r *atomicUserRepo) Update(context.Context, *domain.User) error                    { return nil }
func (r *atomicUserRepo) FindAll(context.Context) ([]*domain.User, error)               { return nil, nil }
func (r *atomicUserRepo) AddPoints(_ context.Context, _ int64, _ int) error             { return r.pointsErr }
func (r *atomicUserRepo) IncrementStreak(context.Context, int64) error                  { return nil }
func (r *atomicUserRepo) ResetStreak(context.Context, int64) error                      { return nil }
func (r *atomicUserRepo) FindByAuthUserID(context.Context, int64) (*domain.User, error) { return nil, nil }
func (r *atomicUserRepo) SetAuthUserID(context.Context, int64, int64) error             { return nil }

// simpleUserRepo implements only UserRepository (no AddPoints).
type simpleUserRepo struct {
	user *domain.User
}

var _ repository.UserRepository = (*simpleUserRepo)(nil)

func (r *simpleUserRepo) FindByTelegramID(context.Context, int64) (*domain.User, error) { return r.user, nil }
func (r *simpleUserRepo) FindByID(context.Context, int64) (*domain.User, error)         { return r.user, nil }
func (r *simpleUserRepo) Create(context.Context, *domain.User) error                    { return nil }
func (r *simpleUserRepo) Update(context.Context, *domain.User) error                    { return nil }
func (r *simpleUserRepo) FindAll(context.Context) ([]*domain.User, error)               { return nil, nil }
func (r *simpleUserRepo) IncrementStreak(context.Context, int64) error                  { return nil }
func (r *simpleUserRepo) ResetStreak(context.Context, int64) error                      { return nil }
func (r *simpleUserRepo) FindByAuthUserID(context.Context, int64) (*domain.User, error) { return nil, nil }
func (r *simpleUserRepo) SetAuthUserID(context.Context, int64, int64) error             { return nil }

type mockProgressRepo struct {
	created   []*domain.Progress
	createErr error
}

func (m *mockProgressRepo) Create(_ context.Context, p *domain.Progress) error {
	m.created = append(m.created, p)
	return m.createErr
}
func (m *mockProgressRepo) FindByUserID(context.Context, int64) ([]*domain.Progress, error) { return nil, nil }
func (m *mockProgressRepo) FindByUserIDSince(context.Context, int64, time.Time) ([]*domain.Progress, error) {
	return nil, nil
}
func (m *mockProgressRepo) SumPointsByUserIDSince(context.Context, int64, time.Time) (int, error) {
	return 0, nil
}
func (m *mockProgressRepo) FindUsersWithTaskCompletionSince(context.Context, time.Time) ([]int64, error) {
	return nil, nil
}
func (m *mockProgressRepo) CountTaskCompletionsByUserSince(context.Context, time.Time) (map[int64]int, error) {
	return nil, nil
}

func TestPointsService_AwardPoints_Atomic(t *testing.T) {
	c := require.New(t)
	progress := &mockProgressRepo{}
	svc := services.NewPointsService(&atomicUserRepo{}, progress)

	err := svc.AwardPoints(context.Background(), 1, 20, "task done")
	c.NoError(err)
	c.Len(progress.created, 1)
	c.Equal(20, progress.created[0].Points)
	c.Equal("task done", progress.created[0].Description)
}

func TestPointsService_DeductPoints_Atomic(t *testing.T) {
	c := require.New(t)
	progress := &mockProgressRepo{}
	svc := services.NewPointsService(&atomicUserRepo{}, progress)

	err := svc.DeductPoints(context.Background(), 1, 10, "penalty")
	c.NoError(err)
	c.Len(progress.created, 1)
	c.Equal(-10, progress.created[0].Points)
}

func TestPointsService_AwardPoints_AtomicError(t *testing.T) {
	c := require.New(t)
	progress := &mockProgressRepo{}
	svc := services.NewPointsService(&atomicUserRepo{pointsErr: errors.New("db error")}, progress)

	err := svc.AwardPoints(context.Background(), 1, 10, "reason")
	c.Error(err)
	c.Contains(err.Error(), "add points")
	c.Empty(progress.created)
}

func TestPointsService_Fallback_NoAtomicAdder(t *testing.T) {
	c := require.New(t)
	user := &domain.User{ID: 1, Points: 50}
	progress := &mockProgressRepo{}
	svc := services.NewPointsService(&simpleUserRepo{user: user}, progress)

	err := svc.AwardPoints(context.Background(), 1, 20, "bonus")
	c.NoError(err)
	c.Equal(70, user.Points)
	c.Len(progress.created, 1)
}

func TestPointsService_Fallback_FloorsAtZero(t *testing.T) {
	c := require.New(t)
	user := &domain.User{ID: 1, Points: 5}
	progress := &mockProgressRepo{}
	svc := services.NewPointsService(&simpleUserRepo{user: user}, progress)

	err := svc.DeductPoints(context.Background(), 1, 100, "big penalty")
	c.NoError(err)
	c.Equal(0, user.Points)
}

func TestPointsService_Fallback_UserNotFound(t *testing.T) {
	c := require.New(t)
	progress := &mockProgressRepo{}
	svc := services.NewPointsService(&simpleUserRepo{user: nil}, progress)

	err := svc.AwardPoints(context.Background(), 99, 10, "bonus")
	c.Error(err)
	c.Contains(err.Error(), "not found")
}

func TestPointsService_ProgressEntryError(t *testing.T) {
	c := require.New(t)
	progress := &mockProgressRepo{createErr: errors.New("progress fail")}
	svc := services.NewPointsService(&atomicUserRepo{}, progress)

	err := svc.AwardPoints(context.Background(), 1, 10, "reason")
	c.Error(err)
}
