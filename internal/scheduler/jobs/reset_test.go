package jobs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/scheduler/jobs"
	"github.com/baiest/discipline/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestDailyResetJob_MarksOverdueAndDeductsPoints(t *testing.T) {
	c := require.New(t)
	taskRepo := &testutil.MockTaskRepo{
		Tasks: []*domain.Task{
			{ID: 1, UserID: 10, Points: 20, Status: domain.TaskStatusPending},
			{ID: 2, UserID: 10, Points: 1, Status: domain.TaskStatusPending},
		},
	}
	userRepo := &testutil.MockUserRepo{}
	pointsSvc := &testutil.MockPointsService{}

	job := jobs.DailyResetJob(taskRepo, userRepo, &testutil.MockProgressRepo{}, pointsSvc, nil)
	job(context.Background())

	c.Len(taskRepo.Updated, 2)
	c.Equal(domain.TaskStatusOverdue, taskRepo.Updated[0].Status)
	c.Len(pointsSvc.DeductCalls, 2)
	c.Equal(10, pointsSvc.DeductCalls[0].Points)  // 20/2
	c.Equal(1, pointsSvc.DeductCalls[1].Points)    // min 1
}

func TestDailyResetJob_NoOverdueTasks(t *testing.T) {
	c := require.New(t)
	taskRepo := &testutil.MockTaskRepo{Tasks: nil}
	pointsSvc := &testutil.MockPointsService{}

	job := jobs.DailyResetJob(taskRepo, &testutil.MockUserRepo{}, &testutil.MockProgressRepo{}, pointsSvc, nil)
	job(context.Background())

	c.Empty(taskRepo.Updated)
	c.Empty(pointsSvc.DeductCalls)
}

func TestDailyResetJob_FindError(t *testing.T) {
	c := require.New(t)
	taskRepo := &testutil.MockTaskRepo{FindErr: errors.New("db error")}
	pointsSvc := &testutil.MockPointsService{}

	job := jobs.DailyResetJob(taskRepo, &testutil.MockUserRepo{}, &testutil.MockProgressRepo{}, pointsSvc, nil)
	job(context.Background()) // should not panic

	c.Empty(pointsSvc.DeductCalls)
}
