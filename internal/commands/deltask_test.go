package commands

import (
	"context"
	"errors"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestDelTaskCommand_Name(t *testing.T) {
	c := require.New(t)
	cmd := NewDelTaskCommand(&testutil.MockSender{}, &testutil.MockUserService{}, &testutil.MockTaskService{})
	c.Equal("deltask", cmd.Name())
}

func TestDelTaskCommand_Execute(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	cmd := NewDelTaskCommand(sender,
		&testutil.MockUserService{User: &domain.User{ID: 1}},
		&testutil.MockTaskService{PendingTasks: []*domain.Task{{ID: 99}}},
	)

	err := cmd.Execute(context.Background(), makeUpdate(1, "u", "U", "/deltask 1"))
	c.NoError(err)
	c.Len(sender.Sent, 1)
}

func TestDelTaskCommand_NoArgs(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	cmd := NewDelTaskCommand(sender, &testutil.MockUserService{User: &domain.User{ID: 1}}, &testutil.MockTaskService{})

	update := makeUpdate(1, "u", "U", "/deltask")
	err := cmd.Execute(context.Background(), update)
	c.NoError(err)
	c.Len(sender.Sent, 1) // usage message
}

func TestDelTaskCommand_DeleteError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	cmd := NewDelTaskCommand(sender,
		&testutil.MockUserService{User: &domain.User{ID: 1}},
		&testutil.MockTaskService{
			PendingTasks: []*domain.Task{{ID: 1}},
			DeleteErr:    errors.New("delete fail"),
		},
	)

	err := cmd.Execute(context.Background(), makeUpdate(1, "u", "U", "/deltask 1"))
	c.Error(err)
}

func TestDelTaskCommand_NilMessage(t *testing.T) {
	c := require.New(t)
	cmd := NewDelTaskCommand(&testutil.MockSender{}, &testutil.MockUserService{}, &testutil.MockTaskService{})
	err := cmd.Execute(context.Background(), tgbotapi.Update{})
	c.NoError(err)
}
