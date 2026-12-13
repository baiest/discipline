package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/baiest/discipline/internal/domain"
)

const taskColumns = `id, user_id, title, description, points, status, recurrence, due_at, completed_at, reminded_at, nag_count, undo_expires_at, last_message_id, created_at, updated_at`

type taskRepository struct {
	db  *sql.DB
	loc *time.Location // configured app timezone for "end of day" calculations
}

// NewTaskRepository returns a SQLite-backed TaskRepository.
// loc is the application timezone (from TIMEZONE env var) used to determine
// day boundaries; pass time.UTC if no timezone is configured.
func NewTaskRepository(db *sql.DB, loc *time.Location) *taskRepository {
	if loc == nil {
		loc = time.UTC
	}
	return &taskRepository{db: db, loc: loc}
}

func (r *taskRepository) Create(ctx context.Context, t *domain.Task) error {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO tasks (user_id, title, description, points, status, recurrence, due_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.UserID, t.Title, t.Description, t.Points, t.Status, t.Recurrence, fmtNullTime(t.DueAt), fmtTime(t.CreatedAt), fmtTime(t.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create task: %w", err)
	}
	t.ID, _ = res.LastInsertId()
	return nil
}

func (r *taskRepository) FindByID(ctx context.Context, id int64) (*domain.Task, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE id = ?`, id)
	return scanTask(row)
}

func (r *taskRepository) FindByUserID(ctx context.Context, userID int64) ([]*domain.Task, error) {
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE user_id = ? ORDER BY created_at DESC`, userID)
}

func (r *taskRepository) FindPendingByUserID(ctx context.Context, userID int64) ([]*domain.Task, error) {
	// Show only tasks that are actionable today: no due date (anytime tasks)
	// or due date is today or earlier. Future-dated tasks (e.g. tomorrow's
	// recurring breakfast) are hidden until their day arrives.
	// Use the configured app timezone so "end of day" matches the user's clock,
	// not the container's system timezone (which is typically UTC).
	now := time.Now().In(r.loc)
	endOfDay := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, r.loc).UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, r.loc).UTC()
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE user_id = ? AND status NOT IN ('done', 'failed')
		   AND (due_at IS NULL OR due_at <= ?)
		   AND (status != 'overdue' OR due_at >= ?)
		 ORDER BY (due_at IS NULL) ASC, due_at ASC, created_at DESC`,
		userID, fmtTime(endOfDay), fmtTime(startOfDay))
}

func (r *taskRepository) Update(ctx context.Context, t *domain.Task) error {
	t.UpdatedAt = time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks
		 SET title=?, description=?, points=?, status=?, recurrence=?, due_at=?, completed_at=?, updated_at=?
		 WHERE id=?`,
		t.Title, t.Description, t.Points, t.Status, t.Recurrence, fmtNullTime(t.DueAt), fmtNullTime(t.CompletedAt), fmtTime(t.UpdatedAt), t.ID,
	)
	return err
}

func (r *taskRepository) Delete(ctx context.Context, id int64) error {
	// Before deleting the task, disassociate it from progress entries to avoid FK violations.
	// This preserves the audit trail while allowing task deletion.
	if _, err := r.db.ExecContext(ctx, `UPDATE progress SET task_id = NULL WHERE task_id = ?`, id); err != nil {
		return fmt.Errorf("disassociate progress: %w", err)
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, id)
	return err
}

// CompleteIfPending fixes the TOCTOU race: the check and the write happen in a
// single atomic SQL statement. If two goroutines race, only one gets
// rows_affected == 1; the other receives ok=false with no error.
// UndoExpiresAt is set to undoExpiresMinutes in the future, allowing the user to revert
// the completion via the undo button within that window.
func (r *taskRepository) CompleteIfPending(ctx context.Context, id, userID int64, completedAt time.Time, undoExpiresMinutes int) (bool, error) {
	now := time.Now().UTC()
	undoExpires := now.Add(time.Duration(undoExpiresMinutes) * time.Minute)
	res, err := r.db.ExecContext(ctx,
		`UPDATE tasks
		 SET status='done', completed_at=?, undo_expires_at=?, updated_at=?
		 WHERE id=? AND user_id=? AND status != 'done'`,
		fmtTime(completedAt), fmtTime(undoExpires), fmtTime(now), id, userID,
	)
	if err != nil {
		return false, fmt.Errorf("complete task: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("rows affected: %w", err)
	}
	return n == 1, nil
}

// AddPoints atomically adjusts user.points with a single UPDATE, avoiding the
// read-modify-write race present in the naive "fetch → mutate → save" pattern.
// It also floors the balance at 0 so points never go negative.
func (r *taskRepository) AddPoints(_ context.Context, _ int64, _ int) error {
	// This method lives on taskRepository only to satisfy the interface in one
	// place; see userRepository.AddPoints for the real implementation.
	panic("use userRepository.AddPoints")
}

func (r *taskRepository) FindOverdue(ctx context.Context, before time.Time) ([]*domain.Task, error) {
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status = 'pending' AND due_at IS NOT NULL AND due_at < ?`, fmtTime(before))
}

func (r *taskRepository) FindExistingOverdue(ctx context.Context) ([]*domain.Task, error) {
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status = 'overdue'`)
}

func (r *taskRepository) queryTasks(ctx context.Context, query string, args ...any) ([]*domain.Task, error) {
	start := time.Now()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Printf("⏱️  queryTasks TIMEOUT (context deadline exceeded)")
		}
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	elapsed := time.Since(start)
	if elapsed > 500*time.Millisecond {
		log.Printf("⚠️  SLOW queryTasks took %v (loaded %d tasks)", elapsed, len(tasks))
	}

	return tasks, rows.Err()
}

func (r *taskRepository) FindDueAndUnreminded(ctx context.Context, before time.Time) ([]*domain.Task, error) {
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status = 'pending' AND due_at IS NOT NULL AND due_at <= ? AND reminded_at IS NULL`, fmtTime(before))
}

func (r *taskRepository) MarkReminded(ctx context.Context, taskID int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET reminded_at = ?, updated_at = ? WHERE id = ?`,
		fmtTime(at), fmtTime(time.Now().UTC()), taskID,
	)
	return err
}

func (r *taskRepository) FindPendingRecurringOverdue(ctx context.Context) ([]*domain.Task, error) {
	now := time.Now().UTC()
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status = 'pending' AND recurrence != '' AND due_at IS NOT NULL AND due_at < ? AND reminded_at IS NOT NULL`,
		fmtTime(now))
}

func (r *taskRepository) FindNaggable(ctx context.Context, remindedBefore time.Time, maxNags int, recurringRemindedBefore time.Time) ([]*domain.Task, error) {
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status = 'pending' AND reminded_at IS NOT NULL AND (
			(recurrence IN ('', 'daily') AND reminded_at < ? AND nag_count < ?)
			OR
			(recurrence IN ('weekly', 'biweekly', 'monthly') AND reminded_at < ? AND nag_count < ?)
		)`,
		fmtTime(remindedBefore), maxNags, fmtTime(recurringRemindedBefore), maxNags)
}

func (r *taskRepository) ResetNagCycle(ctx context.Context, taskID int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET reminded_at = ?, nag_count = 0, updated_at = ? WHERE id = ?`,
		fmtTime(at), fmtTime(time.Now().UTC()), taskID,
	)
	return err
}

func (r *taskRepository) MarkNagged(ctx context.Context, taskID int64, at time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET reminded_at = ?, nag_count = nag_count + 1, updated_at = ? WHERE id = ?`,
		fmtTime(at), fmtTime(time.Now().UTC()), taskID,
	)
	return err
}

func (r *taskRepository) MarkOverdue(ctx context.Context, taskID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = 'overdue', updated_at = ? WHERE id = ?`,
		fmtTime(time.Now().UTC()), taskID,
	)
	return err
}

func (r *taskRepository) SetLastMessageID(ctx context.Context, taskID int64, messageID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET last_message_id = ?, updated_at = ? WHERE id = ?`,
		messageID, fmtTime(time.Now().UTC()), taskID,
	)
	return err
}

func (r *taskRepository) ClearLastMessageID(ctx context.Context, taskID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET last_message_id = NULL, updated_at = ? WHERE id = ?`,
		fmtTime(time.Now().UTC()), taskID,
	)
	return err
}

func (r *taskRepository) MarkFailed(ctx context.Context, taskID, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = 'failed', updated_at = ? WHERE id = ? AND user_id = ? AND status = 'pending'`,
		fmtTime(time.Now().UTC()), taskID, userID,
	)
	return err
}

func (r *taskRepository) ReopenIfDone(ctx context.Context, taskID, userID int64) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE tasks
		 SET status = 'pending', completed_at = NULL, undo_expires_at = NULL, reminded_at = NULL, nag_count = 0, updated_at = ?
		 WHERE id = ? AND user_id = ? AND status = 'done'`,
		fmtTime(time.Now().UTC()), taskID, userID,
	)
	if err != nil {
		return false, fmt.Errorf("reopen task: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("rows affected: %w", err)
	}
	return n == 1, nil
}

func (r *taskRepository) ReviveOverdue(ctx context.Context) (int64, error) {
	// Revive overdue tasks AND failed recurring tasks so they get a fresh chance
	// on the next cycle.
	overdue, err := r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status = 'overdue'
		 OR (status = 'failed' AND recurrence != '')`)
	if err != nil {
		return 0, fmt.Errorf("revive overdue tasks: fetch: %w", err)
	}

	now := time.Now().UTC()
	var count int64
	for _, t := range overdue {
		newDueAt := advanceToNextOccurrence(t.DueAt, t.Recurrence, now, r.loc)
		_, err := r.db.ExecContext(ctx,
			`UPDATE tasks SET status = 'pending', reminded_at = NULL, nag_count = 0, due_at = ?, updated_at = ? WHERE id = ?`,
			fmtNullTime(newDueAt), fmtTime(now), t.ID,
		)
		if err != nil {
			return count, fmt.Errorf("revive task %d: %w", t.ID, err)
		}
		count++
	}
	return count, nil
}

// advanceToNextOccurrence returns the next due_at strictly after now for
// recurring tasks. Non-recurring tasks (or nil due_at) are returned unchanged.
// Advances are performed in the local timezone to preserve the intended
// time-of-day (e.g. a daily task at 12:45 stays at 12:45 local time each day).
func advanceToNextOccurrence(dueAt *time.Time, recurrence domain.Recurrence, now time.Time, loc *time.Location) *time.Time {
	if dueAt == nil || recurrence == domain.RecurrenceNone {
		return dueAt
	}
	if loc == nil {
		loc = time.UTC
	}

	// Convert to local time for advancing
	tLocal := dueAt.In(loc)
	nowLocal := now.In(loc)

	// Advance in local time to preserve time-of-day
	for !tLocal.After(nowLocal) {
		switch recurrence {
		case domain.RecurrenceDaily:
			tLocal = tLocal.AddDate(0, 0, 1)
		case domain.RecurrenceWeekly:
			tLocal = tLocal.AddDate(0, 0, 7)
		case domain.RecurrenceBiweekly:
			tLocal = tLocal.AddDate(0, 0, 14)
		case domain.RecurrenceMonthly:
			tLocal = tLocal.AddDate(0, 1, 0)
		default:
			return dueAt
		}
	}

	// Convert back to UTC for storage
	result := tLocal.UTC()
	return &result
}

func (r *taskRepository) SnoozeTask(ctx context.Context, taskID, userID int64, until time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET due_at = ?, reminded_at = NULL, updated_at = ? WHERE id = ? AND user_id = ? AND status = 'pending'`,
		fmtTime(until), fmtTime(time.Now().UTC()), taskID, userID,
	)
	return err
}

func (r *taskRepository) FindCompletedByUserID(ctx context.Context, userID int64, limit int, since time.Time) ([]*domain.Task, error) {
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE user_id = ? AND status = 'done' AND completed_at >= ? ORDER BY completed_at DESC LIMIT ?`,
		userID, fmtTime(since), limit)
}

func scanTask(s scanner) (*domain.Task, error) {
	t := &domain.Task{}
	err := s.Scan(
		&t.ID, &t.UserID, &t.Title, &t.Description, &t.Points,
		&t.Status, &t.Recurrence, &t.DueAt, &t.CompletedAt, &t.RemindedAt, &t.NagCount, &t.UndoExpiresAt, &t.LastMessageID, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan task: %w", err)
	}
	return t, nil
}
