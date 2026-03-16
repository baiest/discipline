package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
)

type reportService struct {
	users    repository.UserRepository
	tasks    repository.TaskRepository
	progress repository.ProgressRepository
}

// NewReportService creates a ReportService.
func NewReportService(
	users repository.UserRepository,
	tasks repository.TaskRepository,
	progress repository.ProgressRepository,
) ReportService {
	return &reportService{users: users, tasks: tasks, progress: progress}
}

func (s *reportService) GetDailyPoints(ctx context.Context, userID int64, since time.Time) (int, error) {
	return s.progress.SumPointsByUserIDSince(ctx, userID, since)
}

func (s *reportService) GenerateReport(ctx context.Context, userID int64) (*domain.Report, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user %d not found", userID)
	}

	tasks, err := s.tasks.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch tasks: %w", err)
	}

	weeklyPoints, err := s.progress.SumPointsByUserIDSince(ctx, userID, time.Now().AddDate(0, 0, -7))
	if err != nil {
		return nil, fmt.Errorf("sum weekly points: %w", err)
	}

	report := &domain.Report{
		UserID:       userID,
		FirstName:    user.FirstName,
		TotalPoints:  user.Points,
		Streak:       user.Streak,
		WeeklyPoints: weeklyPoints,
		GeneratedAt:  time.Now(),
	}
	for _, t := range tasks {
		switch t.Status {
		case domain.TaskStatusDone:
			report.TasksDone++
		case domain.TaskStatusPending:
			report.TasksPending++
		case domain.TaskStatusOverdue:
			report.TasksOverdue++
		}
	}

	// Count weekly habit completions from the progress log.
	weeklyProgress, err := s.progress.FindByUserIDSince(ctx, userID, time.Now().AddDate(0, 0, -7))
	if err == nil {
		for _, p := range weeklyProgress {
			switch {
			case p.Description == "Hydration: drank a glass of water":
				report.WeeklyHydrationGlasses++
			case p.Description == "Exercise session completed":
				report.WeeklyExerciseSessions++
			case strings.HasPrefix(p.Description, "Pomodoro ") && strings.HasSuffix(p.Description, "completed"):
				report.WeeklyPomodoroBlocks++
			}
		}
	}

	return report, nil
}
