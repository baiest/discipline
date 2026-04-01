package services

import (
	"context"
	"fmt"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

// tagService implements TagService.
type tagService struct {
	tagRepo  repository.TagRepository
	taskRepo repository.TaskRepository
}

// NewTagService creates a new tag service.
func NewTagService(tagRepo repository.TagRepository, taskRepo repository.TaskRepository) TagService {
	return &tagService{
		tagRepo:  tagRepo,
		taskRepo: taskRepo,
	}
}

// GetUserTags returns all tags for a user.
func (s *tagService) GetUserTags(ctx context.Context, userID int64) ([]*domain.Tag, error) {
	return s.tagRepo.FindByUserID(ctx, userID)
}

// GetTaskTags returns all tags for a specific task.
func (s *tagService) GetTaskTags(ctx context.Context, taskID int64) ([]*domain.Tag, error) {
	return s.tagRepo.FindByTaskID(ctx, taskID)
}

// CreateTag creates a new tag for the user (or returns existing tag if already exists).
func (s *tagService) CreateTag(ctx context.Context, userID int64, tagName string) (*domain.Tag, error) {
	return s.tagRepo.FindOrCreate(ctx, userID, tagName)
}

// SetTagsOnTask replaces all tags on a task.
func (s *tagService) SetTagsOnTask(ctx context.Context, userID, taskID int64, tagNames []string) error {
	// First, resolve tag names to IDs, creating tags if needed
	var tagIDs []int64
	for _, name := range tagNames {
		tag, err := s.tagRepo.FindOrCreate(ctx, userID, name)
		if err != nil {
			return fmt.Errorf("find or create tag %q: %w", name, err)
		}
		tagIDs = append(tagIDs, tag.ID)
	}

	// Then set them on the task
	if err := s.tagRepo.SetTaskTags(ctx, taskID, tagIDs); err != nil {
		return fmt.Errorf("set task tags: %w", err)
	}

	return nil
}

// AddTagToTask adds a tag to a task by name.
func (s *tagService) AddTagToTask(ctx context.Context, userID, taskID int64, tagName string) error {
	// Find or create the tag
	tag, err := s.tagRepo.FindOrCreate(ctx, userID, tagName)
	if err != nil {
		return fmt.Errorf("find or create tag %q: %w", tagName, err)
	}

	// Add it to the task
	if err := s.tagRepo.AddTaskTag(ctx, taskID, tag.ID); err != nil {
		return fmt.Errorf("add task tag: %w", err)
	}

	return nil
}

// DeleteTag removes a tag.
func (s *tagService) DeleteTag(ctx context.Context, userID int64, tagName string) error {
	if err := s.tagRepo.Delete(ctx, userID, tagName); err != nil {
		return fmt.Errorf("delete tag: %w", err)
	}
	return nil
}

// UpdateTagColor sets the color for a tag.
func (s *tagService) UpdateTagColor(ctx context.Context, userID int64, tagName, color string) error {
	if err := s.tagRepo.UpdateColor(ctx, userID, tagName, color); err != nil {
		return fmt.Errorf("update tag color: %w", err)
	}
	return nil
}

// FindTasksByTag returns all tasks with a specific tag for the user.
func (s *tagService) FindTasksByTag(ctx context.Context, userID int64, tagName string) ([]*domain.Task, error) {
	tasks, err := s.tagRepo.FindTasksByTag(ctx, userID, tagName)
	if err != nil {
		return nil, fmt.Errorf("find tasks by tag: %w", err)
	}
	// Tags are already populated by FindTasksByTag
	return tasks, nil
}

// GetTagStats returns statistics for a tag.
func (s *tagService) GetTagStats(ctx context.Context, userID int64, tagName string) (*domain.TagStats, error) {
	tasks, err := s.tagRepo.FindTasksByTag(ctx, userID, tagName)
	if err != nil {
		return nil, fmt.Errorf("find tasks by tag: %w", err)
	}

	stats := &domain.TagStats{
		TagName: tagName,
	}

	for _, task := range tasks {
		stats.Total++
		stats.TotalPoints += task.Points

		switch task.Status {
		case domain.TaskStatusDone:
			stats.Done++
		case domain.TaskStatusFailed:
			stats.Failed++
		case domain.TaskStatusPending, domain.TaskStatusOverdue:
			stats.Pending++
		}
	}

	return stats, nil
}

// CountTasksByTag returns pending task counts grouped by tag.
func (s *tagService) CountTasksByTag(ctx context.Context, userID int64) (map[string]int, error) {
	return s.tagRepo.CountTasksByTag(ctx, userID)
}

// PopulateTaskTags populates the Tags field on a slice of tasks (bulk operation).
func (s *tagService) PopulateTaskTags(ctx context.Context, tasks []*domain.Task) error {
	return s.tagRepo.PopulateTaskTags(ctx, tasks)
}
