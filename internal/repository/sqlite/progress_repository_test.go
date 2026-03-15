package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/stretchr/testify/require"
)

func setupProgressRepo(t *testing.T) (*progressRepository, *userRepository, func()) {
	t.Helper()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	return NewProgressRepository(db), NewUserRepository(db), func() { db.Close() }
}

func TestProgressRepo_Create(t *testing.T) {
	c := require.New(t)
	repo, userRepo, cleanup := setupProgressRepo(t)
	defer cleanup()
	ctx := context.Background()

	u := createTestUser(t, userRepo)
	p := &domain.Progress{UserID: u.ID, Description: "test", Points: 10, CreatedAt: time.Now()}
	c.NoError(repo.Create(ctx, p))
	c.Greater(p.ID, int64(0))
}

func TestProgressRepo_FindByUserID(t *testing.T) {
	c := require.New(t)
	repo, userRepo, cleanup := setupProgressRepo(t)
	defer cleanup()
	ctx := context.Background()

	u := createTestUser(t, userRepo)
	now := time.Now()
	c.NoError(repo.Create(ctx, &domain.Progress{UserID: u.ID, Description: "a", Points: 5, CreatedAt: now}))
	c.NoError(repo.Create(ctx, &domain.Progress{UserID: u.ID, Description: "b", Points: 10, CreatedAt: now.Add(time.Second)}))

	entries, err := repo.FindByUserID(ctx, u.ID)
	c.NoError(err)
	c.Len(entries, 2)
	c.Equal("b", entries[0].Description) // ORDER BY created_at DESC
}

func TestProgressRepo_FindByUserIDSince(t *testing.T) {
	c := require.New(t)
	repo, userRepo, cleanup := setupProgressRepo(t)
	defer cleanup()
	ctx := context.Background()

	u := createTestUser(t, userRepo)
	old := time.Now().Add(-48 * time.Hour)
	recent := time.Now()
	c.NoError(repo.Create(ctx, &domain.Progress{UserID: u.ID, Description: "old", Points: 5, CreatedAt: old}))
	c.NoError(repo.Create(ctx, &domain.Progress{UserID: u.ID, Description: "new", Points: 10, CreatedAt: recent}))

	since := time.Now().Add(-24 * time.Hour)
	entries, err := repo.FindByUserIDSince(ctx, u.ID, since)
	c.NoError(err)
	c.Len(entries, 1)
	c.Equal("new", entries[0].Description)
}

func TestProgressRepo_SumPointsByUserIDSince(t *testing.T) {
	c := require.New(t)
	repo, userRepo, cleanup := setupProgressRepo(t)
	defer cleanup()
	ctx := context.Background()

	u := createTestUser(t, userRepo)
	now := time.Now()
	c.NoError(repo.Create(ctx, &domain.Progress{UserID: u.ID, Points: 10, CreatedAt: now}))
	c.NoError(repo.Create(ctx, &domain.Progress{UserID: u.ID, Points: 20, CreatedAt: now}))
	c.NoError(repo.Create(ctx, &domain.Progress{UserID: u.ID, Points: -5, CreatedAt: now}))

	sum, err := repo.SumPointsByUserIDSince(ctx, u.ID, now.Add(-time.Hour))
	c.NoError(err)
	c.Equal(25, sum)
}

func TestProgressRepo_SumPointsByUserIDSince_NoEntries(t *testing.T) {
	c := require.New(t)
	repo, _, cleanup := setupProgressRepo(t)
	defer cleanup()

	sum, err := repo.SumPointsByUserIDSince(context.Background(), 999, time.Now().Add(-time.Hour))
	c.NoError(err)
	c.Equal(0, sum)
}

func TestProgressRepo_WithTaskID(t *testing.T) {
	c := require.New(t)
	repo, userRepo, cleanup := setupProgressRepo(t)
	defer cleanup()
	ctx := context.Background()

	u := createTestUser(t, userRepo)
	taskID := int64(42)

	// need to create the task first for FK
	db := repo.db
	now := time.Now()
	_, err := db.Exec(
		`INSERT INTO tasks (id, user_id, title, points, status, created_at, updated_at) VALUES (?,?,?,?,?,?,?)`,
		taskID, u.ID, "test", 10, "pending", now, now,
	)
	c.NoError(err)

	p := &domain.Progress{UserID: u.ID, TaskID: &taskID, Points: 10, CreatedAt: now}
	c.NoError(repo.Create(ctx, p))

	entries, err := repo.FindByUserID(ctx, u.ID)
	c.NoError(err)
	c.Len(entries, 1)
	c.NotNil(entries[0].TaskID)
	c.Equal(taskID, *entries[0].TaskID)
}

func BenchmarkProgressRepo_Create(b *testing.B) {
	db, _ := Open(":memory:")
	defer db.Close()
	repo := NewProgressRepository(db)
	userRepo := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now()
	u := &domain.User{TelegramID: 1, CreatedAt: now, UpdatedAt: now}
	_ = userRepo.Create(ctx, u)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.Create(ctx, &domain.Progress{UserID: u.ID, Points: 10, CreatedAt: now})
	}
}

func BenchmarkProgressRepo_SumPoints(b *testing.B) {
	db, _ := Open(":memory:")
	defer db.Close()
	repo := NewProgressRepository(db)
	userRepo := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now()
	u := &domain.User{TelegramID: 1, CreatedAt: now, UpdatedAt: now}
	_ = userRepo.Create(ctx, u)
	for i := 0; i < 100; i++ {
		_ = repo.Create(ctx, &domain.Progress{UserID: u.ID, Points: i, CreatedAt: now})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.SumPointsByUserIDSince(ctx, u.ID, now.Add(-time.Hour))
	}
}
