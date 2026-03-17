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

func TestDailyReminderJob_SendsToAllUsers(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{
		Users: []*domain.User{
			{ID: 1, TelegramID: 100, FirstName: "Alice"},
			{ID: 2, TelegramID: 200, FirstName: "Bob"},
		},
	}
	taskSvc := &testutil.MockTaskService{PendingTasks: []*domain.Task{{ID: 1}}}

	job := jobs.DailyReminderJob(sender, userSvc, taskSvc, nil)
	job(context.Background())

	c.Len(sender.Sent, 2)
}

func TestDailyReminderJob_NoPendingTasks(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{
		Users: []*domain.User{{ID: 1, TelegramID: 100, FirstName: "Solo"}},
	}
	taskSvc := &testutil.MockTaskService{}

	job := jobs.DailyReminderJob(sender, userSvc, taskSvc, nil)
	job(context.Background())

	c.Len(sender.Sent, 1) // still sends the "no tasks" message
}

func TestDailyReminderJob_UserListError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{Err: errors.New("fail")}

	job := jobs.DailyReminderJob(sender, userSvc, &testutil.MockTaskService{}, nil)
	job(context.Background())

	c.Empty(sender.Sent)
}
