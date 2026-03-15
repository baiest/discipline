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

func TestFailHandler_Execute(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	handler := NewFailHandler(sender,
		&testutil.MockUserService{User: &domain.User{ID: 1}},
		&testutil.MockTaskService{},
	)

	update := tgbotapi.Update{
		CallbackQuery: &tgbotapi.CallbackQuery{
			ID:   "cb1",
			Data: "fail:42",
			From: &tgbotapi.User{ID: 1, UserName: "u", FirstName: "U"},
			Message: &tgbotapi.Message{
				Chat:      &tgbotapi.Chat{ID: 100},
				MessageID: 5,
			},
		},
	}

	err := handler(context.Background(), update)
	c.NoError(err)
	c.NotEmpty(sender.Callbacks)
	c.NotEmpty(sender.Sent)
}

func TestFailHandler_InvalidID(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	handler := NewFailHandler(sender, &testutil.MockUserService{}, &testutil.MockTaskService{})

	update := tgbotapi.Update{
		CallbackQuery: &tgbotapi.CallbackQuery{
			ID:   "cb1",
			Data: "fail:notanumber",
			From: &tgbotapi.User{ID: 1},
			Message: &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 100}, MessageID: 1},
		},
	}

	err := handler(context.Background(), update)
	c.NoError(err)
	c.NotEmpty(sender.Callbacks) // error acknowledged
}

func TestFailHandler_FailError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	handler := NewFailHandler(sender,
		&testutil.MockUserService{User: &domain.User{ID: 1}},
		&testutil.MockTaskService{FailErr: errors.New("fail error")},
	)

	update := tgbotapi.Update{
		CallbackQuery: &tgbotapi.CallbackQuery{
			ID:   "cb1",
			Data: "fail:42",
			From: &tgbotapi.User{ID: 1, UserName: "u", FirstName: "U"},
			Message: &tgbotapi.Message{Chat: &tgbotapi.Chat{ID: 100}, MessageID: 1},
		},
	}

	err := handler(context.Background(), update)
	c.Error(err)
}

func TestFailHandler_NilCallback(t *testing.T) {
	c := require.New(t)
	handler := NewFailHandler(&testutil.MockSender{}, &testutil.MockUserService{}, &testutil.MockTaskService{})
	err := handler(context.Background(), tgbotapi.Update{})
	c.NoError(err)
}
