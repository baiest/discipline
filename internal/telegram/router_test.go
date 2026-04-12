package telegram

import (
	"context"
	"errors"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/stretchr/testify/require"
)

type mockExecutor struct {
	called string
	err    error
}

func (m *mockExecutor) Execute(_ context.Context, name string, _ tgbotapi.Update) error {
	m.called = name
	return m.err
}

type mockSender struct{}

func (m *mockSender) Send(_ context.Context, _ tgbotapi.Chattable) error { return nil }
func (m *mockSender) SendMessage(_ context.Context, _ tgbotapi.Chattable) (tgbotapi.Message, error) { return tgbotapi.Message{}, nil }
func (m *mockSender) AnswerCallback(_ context.Context, _, _ string) error { return nil }

func makeCommandUpdate(cmd string) tgbotapi.Update {
	return tgbotapi.Update{
		Message: &tgbotapi.Message{
			Text: "/" + cmd,
			Entities: []tgbotapi.MessageEntity{
				{Type: "bot_command", Offset: 0, Length: len(cmd) + 1},
			},
			From: &tgbotapi.User{ID: 1},
			Chat: &tgbotapi.Chat{ID: 100},
		},
	}
}

func TestRouter_DispatchCommand(t *testing.T) {
	c := require.New(t)
	exec := &mockExecutor{}
	router := NewRouter(exec, &mockSender{})

	err := router.Handle(context.Background(), makeCommandUpdate("tasks"))
	c.NoError(err)
	c.Equal("tasks", exec.called)
}

func TestRouter_CommandError(t *testing.T) {
	c := require.New(t)
	exec := &mockExecutor{err: errors.New("cmd fail")}
	router := NewRouter(exec, &mockSender{})

	err := router.Handle(context.Background(), makeCommandUpdate("boom"))
	c.EqualError(err, "cmd fail")
}

func TestRouter_DispatchCallback(t *testing.T) {
	c := require.New(t)
	exec := &mockExecutor{}
	router := NewRouter(exec, &mockSender{})

	called := false
	router.RegisterCallback("done:", func(_ context.Context, _ tgbotapi.Update) error {
		called = true
		return nil
	})

	update := tgbotapi.Update{
		CallbackQuery: &tgbotapi.CallbackQuery{
			Data: "done:42",
			From: &tgbotapi.User{ID: 1},
		},
	}
	err := router.Handle(context.Background(), update)
	c.NoError(err)
	c.True(called)
}

func TestRouter_UnmatchedCallback(t *testing.T) {
	c := require.New(t)
	router := NewRouter(&mockExecutor{}, &mockSender{})

	update := tgbotapi.Update{
		CallbackQuery: &tgbotapi.CallbackQuery{
			Data: "unknown:99",
			From: &tgbotapi.User{ID: 1},
		},
	}
	err := router.Handle(context.Background(), update)
	c.NoError(err)
}

func TestRouter_EmptyUpdate(t *testing.T) {
	c := require.New(t)
	router := NewRouter(&mockExecutor{}, &mockSender{})
	err := router.Handle(context.Background(), tgbotapi.Update{})
	c.NoError(err)
}

func BenchmarkRouter_Handle(b *testing.B) {
	exec := &mockExecutor{}
	router := NewRouter(exec, &mockSender{})
	router.RegisterCallback("done:", func(_ context.Context, _ tgbotapi.Update) error { return nil })
	router.RegisterCallback("fail:", func(_ context.Context, _ tgbotapi.Update) error { return nil })
	update := makeCommandUpdate("tasks")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = router.Handle(context.Background(), update)
	}
}
