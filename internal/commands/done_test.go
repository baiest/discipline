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

func TestDoneCommand_Name(t *testing.T) {
	c := require.New(t)
	cmd := NewDoneCommand(&testutil.MockSender{}, &testutil.MockUserService{}, &testutil.MockTaskService{})
	c.Equal("done", cmd.Name())
}

func TestDoneCommand_TextCommand(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{User: &domain.User{ID: 1}}
	taskSvc := &testutil.MockTaskService{
		PendingTasks:  []*domain.Task{{ID: 42, Title: "Test", Points: 10}},
		CompletedTask: &domain.Task{ID: 42, Title: "Test", Points: 10},
	}
	cmd := NewDoneCommand(sender, userSvc, taskSvc)

	err := cmd.Execute(context.Background(), makeUpdate(1, "u", "U", "/done 1"))
	c.NoError(err)
	c.NotEmpty(sender.Sent)
}

func TestDoneCommand_NoArgs(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	cmd := NewDoneCommand(sender, &testutil.MockUserService{User: &domain.User{ID: 1}}, &testutil.MockTaskService{})

	update := makeUpdate(1, "u", "U", "/done")
	err := cmd.Execute(context.Background(), update)
	c.NoError(err)
	c.Len(sender.Sent, 1) // usage message
}

func TestDoneCommand_Callback(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{User: &domain.User{ID: 1}}
	taskSvc := &testutil.MockTaskService{
		CompletedTask: &domain.Task{ID: 42, Title: "Done task", Points: 15},
	}
	cmd := NewDoneCommand(sender, userSvc, taskSvc)

	update := tgbotapi.Update{
		CallbackQuery: &tgbotapi.CallbackQuery{
			ID:   "cb1",
			Data: "done:42",
			From: &tgbotapi.User{ID: 1, UserName: "u", FirstName: "U"},
			Message: &tgbotapi.Message{
				Chat:      &tgbotapi.Chat{ID: 100},
				MessageID: 5,
			},
		},
	}

	err := cmd.Execute(context.Background(), update)
	c.NoError(err)
	c.NotEmpty(sender.Callbacks)
}

func TestDoneCommand_CompleteError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	taskSvc := &testutil.MockTaskService{
		PendingTasks: []*domain.Task{{ID: 42}},
		CompleteErr:  errors.New("race lost"),
	}
	cmd := NewDoneCommand(sender,
		&testutil.MockUserService{User: &domain.User{ID: 1}},
		taskSvc,
	)

	err := cmd.Execute(context.Background(), makeUpdate(1, "u", "U", "/done 1"))
	c.Error(err)
	c.NotEmpty(sender.Sent) // error message to user
}

func TestDoneCommand_NilUpdate(t *testing.T) {
	c := require.New(t)
	cmd := NewDoneCommand(&testutil.MockSender{}, &testutil.MockUserService{}, &testutil.MockTaskService{})
	err := cmd.Execute(context.Background(), tgbotapi.Update{})
	c.NoError(err)
}
