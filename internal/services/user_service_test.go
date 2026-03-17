package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
	"github.com/stretchr/testify/require"
)

type mockUserRepo struct {
	user      *domain.User
	users     []*domain.User
	findErr   error
	createErr error
	updateErr error
	created   []*domain.User
	updated   []*domain.User
}

func (m *mockUserRepo) FindByTelegramID(context.Context, int64) (*domain.User, error) {
	return m.user, m.findErr
}
func (m *mockUserRepo) FindByID(context.Context, int64) (*domain.User, error) {
	return m.user, m.findErr
}
func (m *mockUserRepo) Create(_ context.Context, u *domain.User) error {
	m.created = append(m.created, u)
	u.ID = int64(len(m.created))
	return m.createErr
}
func (m *mockUserRepo) Update(_ context.Context, u *domain.User) error {
	m.updated = append(m.updated, u)
	return m.updateErr
}
func (m *mockUserRepo) FindAll(context.Context) ([]*domain.User, error) {
	return m.users, m.findErr
}
func (m *mockUserRepo) IncrementStreak(context.Context, int64) error                  { return nil }
func (m *mockUserRepo) ResetStreak(context.Context, int64) error                      { return nil }
func (m *mockUserRepo) FindByAuthUserID(context.Context, int64) (*domain.User, error) { return nil, nil }
func (m *mockUserRepo) SetAuthUserID(context.Context, int64, int64) error             { return nil }

func TestUserService_GetOrCreate_ExistingUser(t *testing.T) {
	c := require.New(t)
	existing := &domain.User{ID: 1, TelegramID: 100, Username: "old", FirstName: "Old"}
	repo := &mockUserRepo{user: existing}
	svc := services.NewUserService(repo)

	user, err := svc.GetOrCreate(context.Background(), 100, "new", "New")
	c.NoError(err)
	c.Equal(int64(1), user.ID)
	c.Equal("new", user.Username)
	c.Equal("New", user.FirstName)
	c.Len(repo.updated, 1)
}

func TestUserService_GetOrCreate_NoProfileChange(t *testing.T) {
	c := require.New(t)
	existing := &domain.User{ID: 1, TelegramID: 100, Username: "same", FirstName: "Same"}
	repo := &mockUserRepo{user: existing}
	svc := services.NewUserService(repo)

	user, err := svc.GetOrCreate(context.Background(), 100, "same", "Same")
	c.NoError(err)
	c.Equal(int64(1), user.ID)
	c.Empty(repo.updated)
}

func TestUserService_GetOrCreate_NewUser(t *testing.T) {
	c := require.New(t)
	repo := &mockUserRepo{}
	svc := services.NewUserService(repo)

	user, err := svc.GetOrCreate(context.Background(), 200, "newbie", "Newbie")
	c.NoError(err)
	c.NotNil(user)
	c.Equal(int64(200), user.TelegramID)
	c.Len(repo.created, 1)
}

func TestUserService_GetOrCreate_FindError(t *testing.T) {
	c := require.New(t)
	svc := services.NewUserService(&mockUserRepo{findErr: errors.New("db down")})

	_, err := svc.GetOrCreate(context.Background(), 100, "", "")
	c.Error(err)
	c.Contains(err.Error(), "find user")
}

func TestUserService_GetOrCreate_CreateError(t *testing.T) {
	c := require.New(t)
	svc := services.NewUserService(&mockUserRepo{createErr: errors.New("insert fail")})

	_, err := svc.GetOrCreate(context.Background(), 100, "", "")
	c.Error(err)
	c.Contains(err.Error(), "create user")
}

func TestUserService_GetOrCreate_UpdateError(t *testing.T) {
	c := require.New(t)
	existing := &domain.User{ID: 1, TelegramID: 100, Username: "old", FirstName: "Old"}
	svc := services.NewUserService(&mockUserRepo{user: existing, updateErr: errors.New("update fail")})

	_, err := svc.GetOrCreate(context.Background(), 100, "new", "New")
	c.Error(err)
	c.Contains(err.Error(), "update user profile")
}

func TestUserService_Delegates(t *testing.T) {
	c := require.New(t)
	u := &domain.User{ID: 1, TelegramID: 100}
	users := []*domain.User{u}
	repo := &mockUserRepo{user: u, users: users}
	svc := services.NewUserService(repo)
	ctx := context.Background()

	got, err := svc.GetByTelegramID(ctx, 100)
	c.NoError(err)
	c.Equal(u, got)

	got, err = svc.GetByID(ctx, 1)
	c.NoError(err)
	c.Equal(u, got)

	all, err := svc.AllUsers(ctx)
	c.NoError(err)
	c.Equal(users, all)
}
