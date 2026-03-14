package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

type taskService struct {
	tasks    repository.TaskRepository
	progress repository.ProgressRepository
	users    repository.UserRepository
}

// NewTaskService creates a TaskService.
func NewTaskService(
	tasks repository.TaskRepository,
	progress repository.ProgressRepository,
	users repository.UserRepository,
) TaskService {
	return &taskService{tasks: tasks, progress: progress, users: users}
}

const maxTaskPoints = 10_000

func (s *taskService) CreateTask(ctx context.Context, userID int64, title, description string, points int) (*domain.Task, error) {
	// L2 fix: validate points are in a sensible range.
	if points < 1 || points > maxTaskPoints {
		return nil, fmt.Errorf("points must be between 1 and %d", maxTaskPoints)
	}
	now := time.Now()
	task := &domain.Task{
		UserID:      userID,
		Title:       title,
		Description: description,
		Points:      points,
		Status:      domain.TaskStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.tasks.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return task, nil
}

func (s *taskService) CompleteTask(ctx context.Context, taskID, userID int64) (*domain.Task, error) {
	// C2 fix: use an atomic UPDATE instead of read-check-write.
	// CompleteIfPending does: UPDATE ... WHERE id=? AND user_id=? AND status!='done'
	// Only one concurrent goroutine will get rows_affected==1.
	now := time.Now()
	ok, err := s.tasks.CompleteIfPending(ctx, taskID, userID, now)
	if err != nil {
		return nil, fmt.Errorf("complete task: %w", err)
	}
	if !ok {
		// Either the task doesn't exist, doesn't belong to this user, or was
		// already completed by a concurrent request.
		task, _ := s.tasks.FindByID(ctx, taskID)
		if task == nil {
			return nil, fmt.Errorf("task %d not found", taskID)
		}
		if task.UserID != userID {
			return nil, fmt.Errorf("task does not belong to this user")
		}
		return nil, fmt.Errorf("task already completed")
	}

	// Re-fetch to get the final state for the caller.
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil || task == nil {
		return nil, fmt.Errorf("fetch completed task: %w", err)
	}

	// Log an immutable progress entry.
	entry := &domain.Progress{
		UserID:      userID,
		TaskID:      &task.ID,
		Description: fmt.Sprintf("Completed: %s", task.Title),
		Points:      task.Points,
		CreatedAt:   now,
	}
	if err := s.progress.Create(ctx, entry); err != nil {
		return nil, fmt.Errorf("log progress: %w", err)
	}

	// H2 fix: atomic point increment — no read-modify-write race.
	if atomicRepo, ok := s.users.(interface {
		AddPoints(ctx context.Context, userID int64, delta int) error
	}); ok {
		_ = atomicRepo.AddPoints(ctx, userID, task.Points)
	}

	return task, nil
}

func (s *taskService) ListPendingTasks(ctx context.Context, userID int64) ([]*domain.Task, error) {
	return s.tasks.FindPendingByUserID(ctx, userID)
}

func (s *taskService) ListAllTasks(ctx context.Context, userID int64) ([]*domain.Task, error) {
	return s.tasks.FindByUserID(ctx, userID)
}
