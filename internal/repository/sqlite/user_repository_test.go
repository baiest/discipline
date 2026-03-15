package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/stretchr/testify/require"
)

func setupUserRepo(t *testing.T) (*userRepository, func()) {
	t.Helper()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	return NewUserRepository(db), func() { db.Close() }
}

func createTestUser(t *testing.T, repo *userRepository) *domain.User {
	t.Helper()
	now := time.Now()
	u := &domain.User{
		TelegramID: 12345,
		Username:   "testuser",
		FirstName:  "Test",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := repo.Create(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	return u
}

func TestUserRepo_Create(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()

	u := createTestUser(t, repo)
	c.Greater(u.ID, int64(0))
}

func TestUserRepo_FindByID(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()

	u := createTestUser(t, repo)
	found, err := repo.FindByID(context.Background(), u.ID)
	c.NoError(err)
	c.NotNil(found)
	c.Equal(u.TelegramID, found.TelegramID)
	c.Equal("testuser", found.Username)
}

func TestUserRepo_FindByID_NotFound(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()

	found, err := repo.FindByID(context.Background(), 999)
	c.NoError(err)
	c.Nil(found)
}

func TestUserRepo_FindByTelegramID(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()

	createTestUser(t, repo)
	found, err := repo.FindByTelegramID(context.Background(), 12345)
	c.NoError(err)
	c.NotNil(found)
	c.Equal("Test", found.FirstName)
}

func TestUserRepo_Update(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()

	u := createTestUser(t, repo)
	u.Username = "updated"
	u.Points = 100
	c.NoError(repo.Update(context.Background(), u))

	found, err := repo.FindByID(context.Background(), u.ID)
	c.NoError(err)
	c.Equal("updated", found.Username)
	c.Equal(100, found.Points)
}

func TestUserRepo_FindAll(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()
	ctx := context.Background()

	now := time.Now()
	c.NoError(repo.Create(ctx, &domain.User{TelegramID: 1, Username: "a", Points: 50, CreatedAt: now, UpdatedAt: now}))
	c.NoError(repo.Create(ctx, &domain.User{TelegramID: 2, Username: "b", Points: 100, CreatedAt: now, UpdatedAt: now}))

	all, err := repo.FindAll(ctx)
	c.NoError(err)
	c.Len(all, 2)
	c.Equal(100, all[0].Points) // ORDER BY points DESC
}

func TestUserRepo_AddPoints(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()
	ctx := context.Background()

	u := createTestUser(t, repo)
	c.NoError(repo.AddPoints(ctx, u.ID, 50))

	found, _ := repo.FindByID(ctx, u.ID)
	c.Equal(50, found.Points)
}

func TestUserRepo_AddPoints_FloorsAtZero(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()
	ctx := context.Background()

	u := createTestUser(t, repo)
	c.NoError(repo.AddPoints(ctx, u.ID, -999))

	found, _ := repo.FindByID(ctx, u.ID)
	c.Equal(0, found.Points)
}

func TestUserRepo_CreateDuplicateTelegramID(t *testing.T) {
	c := require.New(t)
	repo, cleanup := setupUserRepo(t)
	defer cleanup()
	ctx := context.Background()

	now := time.Now()
	c.NoError(repo.Create(ctx, &domain.User{TelegramID: 1, CreatedAt: now, UpdatedAt: now}))
	err := repo.Create(ctx, &domain.User{TelegramID: 1, CreatedAt: now, UpdatedAt: now})
	c.Error(err)
}

func BenchmarkUserRepo_Create(b *testing.B) {
	db, _ := Open(":memory:")
	defer db.Close()
	repo := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.Create(ctx, &domain.User{
			TelegramID: int64(i + 1),
			Username:   "bench",
			CreatedAt:  now,
			UpdatedAt:  now,
		})
	}
}

func BenchmarkUserRepo_FindByID(b *testing.B) {
	db, _ := Open(":memory:")
	defer db.Close()
	repo := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now()
	u := &domain.User{TelegramID: 1, Username: "bench", CreatedAt: now, UpdatedAt: now}
	_ = repo.Create(ctx, u)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.FindByID(ctx, u.ID)
	}
}

func BenchmarkUserRepo_AddPoints(b *testing.B) {
	db, _ := Open(":memory:")
	defer db.Close()
	repo := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now()
	u := &domain.User{TelegramID: 1, Username: "bench", CreatedAt: now, UpdatedAt: now}
	_ = repo.Create(ctx, u)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.AddPoints(ctx, u.ID, 1)
	}
}
