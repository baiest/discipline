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

func makeUpdate(userID int64, username, firstName, text string) tgbotapi.Update {
	// Entity length covers only the /command part, not any arguments.
	cmdLen := len(text)
	for i, ch := range text {
		if i > 0 && ch == ' ' {
			cmdLen = i
			break
		}
	}
	return tgbotapi.Update{
		Message: &tgbotapi.Message{
			Text: text,
			From: &tgbotapi.User{ID: userID, UserName: username, FirstName: firstName},
			Chat: &tgbotapi.Chat{ID: 100},
			Entities: []tgbotapi.MessageEntity{
				{Type: "bot_command", Offset: 0, Length: cmdLen},
			},
		},
	}
}

func TestStartCommand_Name(t *testing.T) {
	c := require.New(t)
	cmd := NewStartCommand(&testutil.MockSender{}, &testutil.MockUserService{})
	c.Equal("start", cmd.Name())
}

func TestStartCommand_Execute(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{User: &domain.User{ID: 1}}
	cmd := NewStartCommand(sender, userSvc)

	err := cmd.Execute(context.Background(), makeUpdate(1, "test", "Test", "/start"))
	c.NoError(err)
	c.Len(sender.Sent, 1)
}

func TestStartCommand_UserServiceError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{Err: errors.New("boom")}
	cmd := NewStartCommand(sender, userSvc)

	err := cmd.Execute(context.Background(), makeUpdate(1, "test", "Test", "/start"))
	c.Error(err)
}
