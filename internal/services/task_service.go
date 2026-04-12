package services

import (
	"context"
	"fmt"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

type taskService struct {
	tasks               repository.TaskRepository
	progress            repository.ProgressRepository
	users               repository.UserRepository
	undoExpiresMinutes  int
	loc                 *time.Location
}

// NewTaskService creates a TaskService.
func NewTaskService(
	tasks repository.TaskRepository,
	progress repository.ProgressRepository,
	users repository.UserRepository,
	undoExpiresMinutes int,
	loc *time.Location,
) TaskService {
	if loc == nil {
		loc = time.UTC
	}
	return &taskService{
		tasks:              tasks,
		progress:           progress,
		users:              users,
		undoExpiresMinutes: undoExpiresMinutes,
		loc:                loc,
	}
}

const maxTaskPoints = 10_000

func (s *taskService) CreateTask(ctx context.Context, input CreateTaskInput) (*domain.Task, error) {
	if input.Points < 1 || input.Points > maxTaskPoints {
		return nil, fmt.Errorf("points must be between 1 and %d", maxTaskPoints)
	}
	now := time.Now().UTC()
	task := &domain.Task{
		UserID:      input.UserID,
		Title:       input.Title,
		Description: input.Description,
		Points:      input.Points,
		Recurrence:  input.Recurrence,
		Status:      domain.TaskStatusPending,
		DueAt:       input.DueAt,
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
	now := time.Now().UTC()
	ok, err := s.tasks.CompleteIfPending(ctx, taskID, userID, now, s.undoExpiresMinutes)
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

	// Schedule the next occurrence for recurring tasks.
	if task.Recurrence != domain.RecurrenceNone {
		next := s.nextDueAt(task.DueAt, task.Recurrence)
		_, _ = s.CreateTask(ctx, CreateTaskInput{
			UserID:      userID,
			Title:       task.Title,
			Description: task.Description,
			Points:      task.Points,
			Recurrence:  task.Recurrence,
			DueAt:       next,
		})
	}

	return task, nil
}

// nextDueAt calculates the next due date for a recurring task in the configured timezone.
// It always starts from the original due date to preserve the time-of-day in local time
// (e.g. a daily task at 12:45 stays at 12:45 local time each day).
// If no due date exists, it advances from now.
func (s *taskService) nextDueAt(current *time.Time, r domain.Recurrence) *time.Time {
	now := time.Now().UTC()
	nowLocal := now.In(s.loc)

	// Use the original due time as base to preserve HH:MM:SS in local time.
	baseLocal := nowLocal
	if current != nil {
		baseLocal = current.In(s.loc)
	}

	var add func(time.Time) time.Time
	switch r {
	case domain.RecurrenceDaily:
		add = func(t time.Time) time.Time { return t.AddDate(0, 0, 1) }
	case domain.RecurrenceWeekly:
		add = func(t time.Time) time.Time { return t.AddDate(0, 0, 7) }
	case domain.RecurrenceBiweekly:
		add = func(t time.Time) time.Time { return t.AddDate(0, 0, 14) }
	case domain.RecurrenceMonthly:
		add = func(t time.Time) time.Time { return t.AddDate(0, 1, 0) }
	default:
		return nil
	}

	next := add(baseLocal)
	// Advance further if still in the past (task was very overdue).
	for !next.After(nowLocal) {
		next = add(next)
	}
	// Convert back to UTC for storage
	result := next.UTC()
	return &result
}

func (s *taskService) DeleteTask(ctx context.Context, taskID, userID int64) error {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("find task: %w", err)
	}
	if task == nil {
		return fmt.Errorf("task %d not found", taskID)
	}
	if task.UserID != userID {
		return fmt.Errorf("task does not belong to this user")
	}
	return s.tasks.Delete(ctx, taskID)
}

func (s *taskService) FindPendingRecurringOverdue(ctx context.Context) ([]*domain.Task, error) {
	return s.tasks.FindPendingRecurringOverdue(ctx)
}

func (s *taskService) FindNaggable(ctx context.Context, olderThan time.Duration, maxNags int, recurringOlderThan time.Duration) ([]*domain.Task, error) {
	now := time.Now().UTC()
	return s.tasks.FindNaggable(ctx, now.Add(-olderThan), maxNags, now.Add(-recurringOlderThan))
}

func (s *taskService) FindDueAndUnreminded(ctx context.Context) ([]*domain.Task, error) {
	return s.tasks.FindDueAndUnreminded(ctx, time.Now().UTC())
}

func (s *taskService) MarkReminded(ctx context.Context, taskID int64) error {
	return s.tasks.MarkReminded(ctx, taskID, time.Now().UTC())
}

func (s *taskService) ResetNagCycle(ctx context.Context, taskID int64) error {
	return s.tasks.ResetNagCycle(ctx, taskID, time.Now().UTC())
}

func (s *taskService) MarkNagged(ctx context.Context, taskID int64) error {
	return s.tasks.MarkNagged(ctx, taskID, time.Now().UTC())
}

func (s *taskService) MarkOverdue(ctx context.Context, taskID int64) error {
	return s.tasks.MarkOverdue(ctx, taskID)
}

func (s *taskService) FailTask(ctx context.Context, taskID, userID int64) error {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("find task: %w", err)
	}
	if task == nil {
		return fmt.Errorf("task %d not found", taskID)
	}
	if task.UserID != userID {
		return fmt.Errorf("task does not belong to this user")
	}
	return s.tasks.MarkFailed(ctx, taskID, userID)
}

func (s *taskService) SnoozeTask(ctx context.Context, taskID, userID int64) error {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("find task: %w", err)
	}
	if task == nil {
		return fmt.Errorf("task %d not found", taskID)
	}
	if task.UserID != userID {
		return fmt.Errorf("task does not belong to this user")
	}
	return s.tasks.SnoozeTask(ctx, taskID, userID, time.Now().UTC().Add(5*time.Minute))
}

func (s *taskService) ReopenTask(ctx context.Context, taskID, userID int64) (*domain.Task, error) {
	// Fetch first to capture the points value before the status changes.
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("find task: %w", err)
	}
	if task == nil {
		return nil, fmt.Errorf("task %d not found", taskID)
	}
	if task.UserID != userID {
		return nil, fmt.Errorf("task does not belong to this user")
	}

	ok, err := s.tasks.ReopenIfDone(ctx, taskID, userID)
	if err != nil {
		return nil, fmt.Errorf("reopen task: %w", err)
	}
	if !ok {
		return nil, fmt.Errorf("task is not in done state")
	}

	// Reverse the points awarded when the task was completed.
	if atomicRepo, ok := s.users.(interface {
		AddPoints(ctx context.Context, userID int64, delta int) error
	}); ok {
		_ = atomicRepo.AddPoints(ctx, userID, -task.Points)
	}

	// Log the reversal so the progress history is accurate.
	now := time.Now().UTC()
	entry := &domain.Progress{
		UserID:      userID,
		TaskID:      &task.ID,
		Description: fmt.Sprintf("Reopened: %s", task.Title),
		Points:      -task.Points,
		CreatedAt:   now,
	}
	_ = s.progress.Create(ctx, entry)

	return task, nil
}

func (s *taskService) ListPendingTasks(ctx context.Context, userID int64) ([]*domain.Task, error) {
	return s.tasks.FindPendingByUserID(ctx, userID)
}

func (s *taskService) ListAllTasks(ctx context.Context, userID int64) ([]*domain.Task, error) {
	return s.tasks.FindByUserID(ctx, userID)
}

func (s *taskService) FindByID(ctx context.Context, taskID int64) (*domain.Task, error) {
	return s.tasks.FindByID(ctx, taskID)
}

func (s *taskService) ListRecentlyCompleted(ctx context.Context, userID int64, limit int, since time.Time) ([]*domain.Task, error) {
	return s.tasks.FindCompletedByUserID(ctx, userID, limit, since)
}

func (s *taskService) SetLastMessageID(ctx context.Context, taskID int64, messageID int) error {
	return s.tasks.SetLastMessageID(ctx, taskID, messageID)
}

func (s *taskService) ClearLastMessageID(ctx context.Context, taskID int64) error {
	return s.tasks.ClearLastMessageID(ctx, taskID)
}
