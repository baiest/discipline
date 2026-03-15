package telegram

import (
	"context"
	"errors"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/stretchr/testify/require"
)

func makeMessageUpdate(userID int64, username string) tgbotapi.Update {
	return tgbotapi.Update{
		UpdateID: 1,
		Message: &tgbotapi.Message{
			From: &tgbotapi.User{ID: userID, UserName: username},
			Chat: &tgbotapi.Chat{ID: 100},
		},
	}
}

func makeCallbackUpdate(userID int64, data string) tgbotapi.Update {
	return tgbotapi.Update{
		UpdateID: 2,
		CallbackQuery: &tgbotapi.CallbackQuery{
			From: &tgbotapi.User{ID: userID},
			Data: data,
		},
	}
}

func TestAuthMiddleware_EmptyAllowlist(t *testing.T) {
	c := require.New(t)
	called := false
	mw := AuthMiddleware(nil)
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		called = true
		return nil
	})

	err := handler(context.Background(), makeMessageUpdate(999, "anyone"))
	c.NoError(err)
	c.True(called)
}

func TestAuthMiddleware_AllowedUser(t *testing.T) {
	c := require.New(t)
	called := false
	mw := AuthMiddleware([]int64{42, 99})
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		called = true
		return nil
	})

	err := handler(context.Background(), makeMessageUpdate(42, "allowed"))
	c.NoError(err)
	c.True(called)
}

func TestAuthMiddleware_RejectedUser(t *testing.T) {
	c := require.New(t)
	called := false
	mw := AuthMiddleware([]int64{42})
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		called = true
		return nil
	})

	err := handler(context.Background(), makeMessageUpdate(999, "intruder"))
	c.NoError(err)
	c.False(called)
}

func TestAuthMiddleware_CallbackAllowed(t *testing.T) {
	c := require.New(t)
	called := false
	mw := AuthMiddleware([]int64{42})
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		called = true
		return nil
	})

	err := handler(context.Background(), makeCallbackUpdate(42, "done:1"))
	c.NoError(err)
	c.True(called)
}

func TestAuthMiddleware_CallbackRejected(t *testing.T) {
	c := require.New(t)
	called := false
	mw := AuthMiddleware([]int64{42})
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		called = true
		return nil
	})

	err := handler(context.Background(), makeCallbackUpdate(999, "done:1"))
	c.NoError(err)
	c.False(called)
}

func TestAuthMiddleware_UnknownUpdateType(t *testing.T) {
	c := require.New(t)
	called := false
	mw := AuthMiddleware([]int64{42})
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		called = true
		return nil
	})

	err := handler(context.Background(), tgbotapi.Update{})
	c.NoError(err)
	c.False(called)
}

func TestRecoveryMiddleware_NoPanic(t *testing.T) {
	c := require.New(t)
	mw := RecoveryMiddleware()
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		return errors.New("normal error")
	})

	err := handler(context.Background(), tgbotapi.Update{})
	c.EqualError(err, "normal error")
}

func TestRecoveryMiddleware_CatchesPanic(t *testing.T) {
	c := require.New(t)
	mw := RecoveryMiddleware()
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		panic("kaboom")
	})

	err := handler(context.Background(), tgbotapi.Update{UpdateID: 42})
	c.NoError(err)
}

func TestLoggingMiddleware(t *testing.T) {
	c := require.New(t)
	called := false
	mw := LoggingMiddleware()
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		called = true
		return nil
	})

	err := handler(context.Background(), makeMessageUpdate(1, "test"))
	c.NoError(err)
	c.True(called)
}

func TestLoggingMiddleware_PropagatesError(t *testing.T) {
	c := require.New(t)
	mw := LoggingMiddleware()
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error {
		return errors.New("fail")
	})

	err := handler(context.Background(), makeMessageUpdate(1, "test"))
	c.EqualError(err, "fail")
}

func BenchmarkAuthMiddleware(b *testing.B) {
	ids := make([]int64, 100)
	for i := range ids {
		ids[i] = int64(i + 1)
	}
	mw := AuthMiddleware(ids)
	handler := mw(func(_ context.Context, _ tgbotapi.Update) error { return nil })
	update := makeMessageUpdate(50, "user50")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = handler(context.Background(), update)
	}
}
