package commands

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/testutil"
	"github.com/stretchr/testify/require"
)

func newStatusCmd(sender *testutil.MockSender, users *testutil.MockUserService, tasks *testutil.MockTaskService) Command {
	return NewStatusCommand(sender, users, tasks,
		&testutil.MockHydrationService{}, &testutil.MockExerciseService{},
		&testutil.MockPomodoroService{}, &testutil.MockReportService{}, time.UTC)
}

func TestStatusCommand_Name(t *testing.T) {
	c := require.New(t)
	cmd := newStatusCmd(&testutil.MockSender{}, &testutil.MockUserService{}, &testutil.MockTaskService{})
	c.Equal("status", cmd.Name())
}

func TestStatusCommand_Execute(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{User: &domain.User{ID: 1, FirstName: "Ana", Points: 42, Streak: 3}}
	taskSvc := &testutil.MockTaskService{PendingTasks: []*domain.Task{{}, {}}}
	cmd := newStatusCmd(sender, userSvc, taskSvc)

	err := cmd.Execute(context.Background(), makeUpdate(1, "ana", "Ana", "/status"))
	c.NoError(err)
	c.Len(sender.Sent, 1)
}

func TestStatusCommand_UserError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	cmd := newStatusCmd(sender, &testutil.MockUserService{Err: errors.New("fail")}, &testutil.MockTaskService{})

	err := cmd.Execute(context.Background(), makeUpdate(1, "", "", "/status"))
	c.Error(err)
}

func TestStatusCommand_TasksError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	cmd := newStatusCmd(sender,
		&testutil.MockUserService{User: &domain.User{ID: 1}},
		&testutil.MockTaskService{ListErr: errors.New("fail")},
	)

	err := cmd.Execute(context.Background(), makeUpdate(1, "", "", "/status"))
	c.Error(err)
}
