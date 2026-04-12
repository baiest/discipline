package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/scheduler/jobs"
	"github.com/baiest/discipline/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestTaskReminderJob_SendsReminders(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{User: &domain.User{ID: 1, TelegramID: 100}}
	taskSvc := &testutil.MockTaskService{
		DueTasks: []*domain.Task{
			{ID: 10, UserID: 1, Title: "Workout", Points: 15},
		},
	}

	job := jobs.TaskReminderJob(sender, userSvc, taskSvc, nil, time.UTC, 22, 7)
	job(context.Background())

	c.Equal([]int64{10}, taskSvc.RemindedIDs)
	c.Len(sender.Sent, 1)
}

func TestTaskReminderJob_MarkRemindedError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	taskSvc := &testutil.MockTaskService{
		DueTasks:  []*domain.Task{{ID: 10, UserID: 1}},
		RemindErr: errors.New("db fail"),
	}

	job := jobs.TaskReminderJob(sender, &testutil.MockUserService{}, taskSvc, nil, time.UTC, 22, 7)
	job(context.Background())

	c.Empty(sender.Sent) // skipped because mark failed
}

func TestTaskReminderJob_NoDueTasks(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	taskSvc := &testutil.MockTaskService{DueTasks: nil}

	job := jobs.TaskReminderJob(sender, &testutil.MockUserService{}, taskSvc, nil, time.UTC, 22, 7)
	job(context.Background())

	c.Empty(sender.Sent)
}

func TestTaskReminderJob_FindError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	taskSvc := &testutil.MockTaskService{DueErr: errors.New("fail")}

	job := jobs.TaskReminderJob(sender, &testutil.MockUserService{}, taskSvc, nil, time.UTC, 22, 7)
	job(context.Background())

	c.Empty(sender.Sent)
}

func TestTaskReminderJob_UserNotFound(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{User: nil}
	taskSvc := &testutil.MockTaskService{
		DueTasks: []*domain.Task{{ID: 10, UserID: 1}},
	}

	job := jobs.TaskReminderJob(sender, userSvc, taskSvc, nil, time.UTC, 22, 7)
	job(context.Background())

	c.Empty(sender.Sent)
}
