package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
	"github.com/stretchr/testify/require"
)

type reportUserRepo struct {
	user    *domain.User
	findErr error
}

func (r *reportUserRepo) FindByTelegramID(context.Context, int64) (*domain.User, error) { return r.user, r.findErr }
func (r *reportUserRepo) FindByID(context.Context, int64) (*domain.User, error)         { return r.user, r.findErr }
func (r *reportUserRepo) Create(context.Context, *domain.User) error                    { return nil }
func (r *reportUserRepo) Update(context.Context, *domain.User) error                    { return nil }
func (r *reportUserRepo) FindAll(context.Context) ([]*domain.User, error)               { return nil, nil }
func (r *reportUserRepo) IncrementStreak(context.Context, int64) error                  { return nil }
func (r *reportUserRepo) ResetStreak(context.Context, int64) error                      { return nil }
func (r *reportUserRepo) FindByAuthUserID(context.Context, int64) (*domain.User, error) { return nil, nil }
func (r *reportUserRepo) SetAuthUserID(context.Context, int64, int64) error             { return nil }

type reportTaskRepo struct {
	tasks   []*domain.Task
	findErr error
}

func (r *reportTaskRepo) Create(context.Context, *domain.Task) error                           { return nil }
func (r *reportTaskRepo) FindByID(context.Context, int64) (*domain.Task, error)                { return nil, nil }
func (r *reportTaskRepo) FindByUserID(context.Context, int64) ([]*domain.Task, error)          { return r.tasks, r.findErr }
func (r *reportTaskRepo) FindPendingByUserID(context.Context, int64) ([]*domain.Task, error)   { return nil, nil }
func (r *reportTaskRepo) Update(context.Context, *domain.Task) error                           { return nil }
func (r *reportTaskRepo) Delete(context.Context, int64) error                                  { return nil }
func (r *reportTaskRepo) FindOverdue(context.Context, time.Time) ([]*domain.Task, error)       { return nil, nil }
func (r *reportTaskRepo) CompleteIfPending(context.Context, int64, int64, time.Time, int) (bool, error) { return false, nil }
func (r *reportTaskRepo) FindDueAndUnreminded(context.Context, time.Time) ([]*domain.Task, error)  { return nil, nil }
func (r *reportTaskRepo) MarkReminded(context.Context, int64, time.Time) error                     { return nil }
func (r *reportTaskRepo) SnoozeTask(context.Context, int64, int64, time.Time) error                { return nil }
func (r *reportTaskRepo) FindNaggable(context.Context, time.Time, int, time.Time) ([]*domain.Task, error) { return nil, nil }
func (r *reportTaskRepo) FindPendingRecurringOverdue(context.Context) ([]*domain.Task, error)         { return nil, nil }
func (r *reportTaskRepo) ResetNagCycle(context.Context, int64, time.Time) error                       { return nil }
func (r *reportTaskRepo) FindExistingOverdue(context.Context) ([]*domain.Task, error)                 { return nil, nil }
func (r *reportTaskRepo) SetLastMessageID(context.Context, int64, int) error                          { return nil }
func (r *reportTaskRepo) ClearLastMessageID(context.Context, int64) error                             { return nil }
func (r *reportTaskRepo) MarkNagged(context.Context, int64, time.Time) error                       { return nil }
func (r *reportTaskRepo) MarkOverdue(context.Context, int64) error                                 { return nil }
func (r *reportTaskRepo) MarkFailed(context.Context, int64, int64) error                           { return nil }
func (r *reportTaskRepo) ReviveOverdue(context.Context) (int64, error)                             { return 0, nil }
func (r *reportTaskRepo) ReopenIfDone(context.Context, int64, int64) (bool, error)                 { return false, nil }
func (r *reportTaskRepo) FindCompletedByUserID(context.Context, int64, int, time.Time) ([]*domain.Task, error) { return nil, nil }

type reportProgressRepo struct {
	sum    int
	sumErr error
}

func (r *reportProgressRepo) Create(context.Context, *domain.Progress) error                         { return nil }
func (r *reportProgressRepo) FindByUserID(context.Context, int64) ([]*domain.Progress, error)        { return nil, nil }
func (r *reportProgressRepo) FindByUserIDSince(context.Context, int64, time.Time) ([]*domain.Progress, error) {
	return nil, nil
}
func (r *reportProgressRepo) SumPointsByUserIDSince(context.Context, int64, time.Time) (int, error) {
	return r.sum, r.sumErr
}
func (r *reportProgressRepo) FindUsersWithTaskCompletionSince(context.Context, time.Time) ([]int64, error) {
	return nil, nil
}
func (r *reportProgressRepo) CountTaskCompletionsByUserSince(context.Context, time.Time) (map[int64]int, error) {
	return nil, nil
}

func TestReportService_GenerateReport(t *testing.T) {
	c := require.New(t)
	user := &domain.User{ID: 1, FirstName: "Test", Points: 100, Streak: 5}
	tasks := []*domain.Task{
		{Status: domain.TaskStatusDone},
		{Status: domain.TaskStatusDone},
		{Status: domain.TaskStatusPending},
		{Status: domain.TaskStatusOverdue},
		{Status: domain.TaskStatusFailed},
	}

	svc := services.NewReportService(
		&reportUserRepo{user: user},
		&reportTaskRepo{tasks: tasks},
		&reportProgressRepo{sum: 42},
	)

	report, err := svc.GenerateReport(context.Background(), 1)
	c.NoError(err)
	c.Equal(int64(1), report.UserID)
	c.Equal("Test", report.FirstName)
	c.Equal(100, report.TotalPoints)
	c.Equal(5, report.Streak)
	c.Equal(42, report.WeeklyPoints)
	c.Equal(2, report.TasksDone)
	c.Equal(1, report.TasksPending)
	c.Equal(1, report.TasksOverdue)
}

func TestReportService_UserNotFound(t *testing.T) {
	c := require.New(t)
	svc := services.NewReportService(&reportUserRepo{}, &reportTaskRepo{}, &reportProgressRepo{})

	_, err := svc.GenerateReport(context.Background(), 99)
	c.Error(err)
	c.Contains(err.Error(), "not found")
}

func TestReportService_FetchUserError(t *testing.T) {
	c := require.New(t)
	svc := services.NewReportService(
		&reportUserRepo{findErr: errors.New("db")},
		&reportTaskRepo{},
		&reportProgressRepo{},
	)

	_, err := svc.GenerateReport(context.Background(), 1)
	c.Error(err)
	c.Contains(err.Error(), "fetch user")
}

func TestReportService_FetchTasksError(t *testing.T) {
	c := require.New(t)
	svc := services.NewReportService(
		&reportUserRepo{user: &domain.User{ID: 1}},
		&reportTaskRepo{findErr: errors.New("db")},
		&reportProgressRepo{},
	)

	_, err := svc.GenerateReport(context.Background(), 1)
	c.Error(err)
	c.Contains(err.Error(), "fetch tasks")
}

func TestReportService_SumPointsError(t *testing.T) {
	c := require.New(t)
	svc := services.NewReportService(
		&reportUserRepo{user: &domain.User{ID: 1}},
		&reportTaskRepo{},
		&reportProgressRepo{sumErr: errors.New("db")},
	)

	_, err := svc.GenerateReport(context.Background(), 1)
	c.Error(err)
	c.Contains(err.Error(), "sum weekly points")
}
