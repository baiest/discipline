package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

// tagRepository implements repository.TagRepository using SQLite.
type tagRepository struct {
	db *sql.DB
}

// NewTagRepository creates a new tag repository.
func NewTagRepository(db *sql.DB) repository.TagRepository {
	return &tagRepository{db: db}
}

// FindOrCreate gets or creates a tag for the user.
func (r *tagRepository) FindOrCreate(ctx context.Context, userID int64, name string) (*domain.Tag, error) {
	// Try INSERT OR IGNORE first
	_, _ = r.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO tags (user_id, name, color)
		VALUES (?, ?, '')
	`, userID, name)

	// Then SELECT the tag (either just created or already existed)
	var tag domain.Tag
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, name, color
		FROM tags
		WHERE user_id = ? AND name = ?
	`, userID, name).Scan(&tag.ID, &tag.UserID, &tag.Name, &tag.Color)

	if err != nil {
		return nil, fmt.Errorf("find or create tag: %w", err)
	}

	return &tag, nil
}

// SetTaskTags replaces all tags on a task.
func (r *tagRepository) SetTaskTags(ctx context.Context, taskID int64, tagIDs []int64) error {
	// Clear existing tags
	_, err := r.db.ExecContext(ctx, `DELETE FROM task_tags WHERE task_id = ?`, taskID)
	if err != nil {
		return fmt.Errorf("clear task tags: %w", err)
	}

	if len(tagIDs) == 0 {
		return nil
	}

	// Insert new tags
	for _, tagID := range tagIDs {
		_, err := r.db.ExecContext(ctx, `
			INSERT OR IGNORE INTO task_tags (task_id, tag_id)
			VALUES (?, ?)
		`, taskID, tagID)
		if err != nil {
			return fmt.Errorf("set task tag %d: %w", tagID, err)
		}
	}

	return nil
}

// AddTaskTag adds a tag to a task (idempotent).
func (r *tagRepository) AddTaskTag(ctx context.Context, taskID, tagID int64) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO task_tags (task_id, tag_id)
		VALUES (?, ?)
	`, taskID, tagID)
	if err != nil {
		return fmt.Errorf("add task tag: %w", err)
	}
	return nil
}

// FindByTaskID returns all tags for a task.
func (r *tagRepository) FindByTaskID(ctx context.Context, taskID int64) ([]*domain.Tag, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.user_id, t.name, t.color
		FROM tags t
		INNER JOIN task_tags tt ON t.id = tt.tag_id
		WHERE tt.task_id = ?
		ORDER BY t.name
	`, taskID)
	if err != nil {
		return nil, fmt.Errorf("find tags by task: %w", err)
	}
	defer rows.Close()

	var tags []*domain.Tag
	for rows.Next() {
		var tag domain.Tag
		if err := rows.Scan(&tag.ID, &tag.UserID, &tag.Name, &tag.Color); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		tags = append(tags, &tag)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags: %w", err)
	}

	return tags, nil
}

// PopulateTaskTags populates the Tags field on a slice of tasks (bulk operation to avoid N+1).
func (r *tagRepository) PopulateTaskTags(ctx context.Context, tasks []*domain.Task) error {
	if len(tasks) == 0 {
		return nil
	}

	start := time.Now()
	defer func() {
		elapsed := time.Since(start)
		if elapsed > 100*time.Millisecond {
			log.Printf("⚠️  SLOW PopulateTaskTags took %v (tasks=%d)", elapsed, len(tasks))
		}
	}()

	// Collect task IDs
	taskIDs := make([]int64, len(tasks))
	taskMap := make(map[int64]*domain.Task)
	for i, t := range tasks {
		taskIDs[i] = t.ID
		taskMap[t.ID] = t
	}

	// Query all tags for all tasks in one go
	placeholders := ""
	args := make([]interface{}, len(taskIDs))
	for i, id := range taskIDs {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "?"
		args[i] = id
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT tt.task_id, t.name
		FROM tags t
		INNER JOIN task_tags tt ON t.id = tt.tag_id
		WHERE tt.task_id IN (`+placeholders+`)
		ORDER BY tt.task_id, t.name
	`, args...)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Printf("⏱️  PopulateTaskTags TIMEOUT (context deadline exceeded, tasks=%d)", len(tasks))
		}
		return fmt.Errorf("populate task tags: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var taskID int64
		var tagName string
		if err := rows.Scan(&taskID, &tagName); err != nil {
			return fmt.Errorf("scan task tag: %w", err)
		}
		if task, ok := taskMap[taskID]; ok {
			task.Tags = append(task.Tags, tagName)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate task tags: %w", err)
	}

	return nil
}

// FindByUserID returns all tags for a user.
func (r *tagRepository) FindByUserID(ctx context.Context, userID int64) ([]*domain.Tag, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, name, color
		FROM tags
		WHERE user_id = ?
		ORDER BY name
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("find tags by user: %w", err)
	}
	defer rows.Close()

	var tags []*domain.Tag
	for rows.Next() {
		var tag domain.Tag
		if err := rows.Scan(&tag.ID, &tag.UserID, &tag.Name, &tag.Color); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		tags = append(tags, &tag)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags: %w", err)
	}

	return tags, nil
}

// FindTasksByTag returns all tasks with a specific tag for the user.
func (r *tagRepository) FindTasksByTag(ctx context.Context, userID int64, tagName string) ([]*domain.Task, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.user_id, t.title, t.description, t.points, t.status, t.recurrence,
		       t.due_at, t.completed_at, t.reminded_at, t.nag_count, t.undo_expires_at,
		       t.last_message_id, t.created_at, t.updated_at
		FROM tasks t
		INNER JOIN task_tags tt ON t.id = tt.task_id
		INNER JOIN tags tg ON tt.tag_id = tg.id
		WHERE t.user_id = ? AND tg.name = ?
		ORDER BY t.due_at, t.id
	`, userID, tagName)
	if err != nil {
		return nil, fmt.Errorf("find tasks by tag: %w", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		var task domain.Task
		if err := rows.Scan(
			&task.ID, &task.UserID, &task.Title, &task.Description,
			&task.Points, &task.Status, &task.Recurrence,
			&task.DueAt, &task.CompletedAt, &task.RemindedAt,
			&task.NagCount, &task.UndoExpiresAt, &task.LastMessageID,
			&task.CreatedAt, &task.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}

		// Populate tags for this task
		tags, err := r.FindByTaskID(ctx, task.ID)
		if err != nil {
			return nil, fmt.Errorf("load tags for task %d: %w", task.ID, err)
		}
		for _, tag := range tags {
			task.Tags = append(task.Tags, tag.Name)
		}

		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return tasks, nil
}

// Delete removes a tag and its associations.
func (r *tagRepository) Delete(ctx context.Context, userID int64, name string) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM tags
		WHERE user_id = ? AND name = ?
	`, userID, name)
	if err != nil {
		return fmt.Errorf("delete tag: %w", err)
	}
	return nil
}

// UpdateColor sets the color for a tag.
func (r *tagRepository) UpdateColor(ctx context.Context, userID int64, name, color string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE tags
		SET color = ?
		WHERE user_id = ? AND name = ?
	`, color, userID, name)
	if err != nil {
		return fmt.Errorf("update tag color: %w", err)
	}
	return nil
}

// CountTasksByTag returns the count of pending tasks for each tag of the user.
func (r *tagRepository) CountTasksByTag(ctx context.Context, userID int64) (map[string]int, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT tg.name, COUNT(DISTINCT t.id) as count
		FROM tags tg
		LEFT JOIN task_tags tt ON tg.id = tt.tag_id
		LEFT JOIN tasks t ON tt.task_id = t.id AND t.status = 'pending'
		WHERE tg.user_id = ?
		GROUP BY tg.name
		ORDER BY tg.name
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("count tasks by tag: %w", err)
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var name string
		var count int
		if err := rows.Scan(&name, &count); err != nil {
			return nil, fmt.Errorf("scan count: %w", err)
		}
		counts[name] = count
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate counts: %w", err)
	}

	return counts, nil
}
