package commands

import (
	"context"
	"errors"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/stretchr/testify/require"
)

type stubCommand struct {
	name    string
	execErr error
	called  bool
}

func (s *stubCommand) Name() string { return s.name }
func (s *stubCommand) Execute(_ context.Context, _ tgbotapi.Update) error {
	s.called = true
	return s.execErr
}

func TestRegistry_RegisterAndGet(t *testing.T) {
	c := require.New(t)
	r := NewRegistry()
	cmd := &stubCommand{name: "test"}
	r.Register(cmd)

	c.Equal(cmd, r.Get("test"))
	c.Nil(r.Get("nonexistent"))
}

func TestRegistry_RegisterDuplicatePanics(t *testing.T) {
	c := require.New(t)
	r := NewRegistry()
	r.Register(&stubCommand{name: "dup"})
	c.Panics(func() { r.Register(&stubCommand{name: "dup"}) })
}

func TestRegistry_Execute(t *testing.T) {
	c := require.New(t)
	r := NewRegistry()
	cmd := &stubCommand{name: "run"}
	r.Register(cmd)

	err := r.Execute(context.Background(), "run", tgbotapi.Update{})
	c.NoError(err)
	c.True(cmd.called)
}

func TestRegistry_Execute_PropagatesError(t *testing.T) {
	c := require.New(t)
	r := NewRegistry()
	r.Register(&stubCommand{name: "fail", execErr: errors.New("boom")})

	err := r.Execute(context.Background(), "fail", tgbotapi.Update{})
	c.EqualError(err, "boom")
}

func TestRegistry_Execute_UnknownCommand(t *testing.T) {
	c := require.New(t)
	r := NewRegistry()
	err := r.Execute(context.Background(), "missing", tgbotapi.Update{})
	c.NoError(err)
}

func TestRegistry_All(t *testing.T) {
	c := require.New(t)
	r := NewRegistry()
	r.Register(&stubCommand{name: "a"})
	r.Register(&stubCommand{name: "b"})

	all := r.All()
	c.Len(all, 2)
	names := map[string]bool{}
	for _, cmd := range all {
		names[cmd.Name()] = true
	}
	c.True(names["a"])
	c.True(names["b"])
}

func BenchmarkRegistry_Get(b *testing.B) {
	r := NewRegistry()
	for _, name := range []string{"start", "tasks", "done", "status", "report", "deltask", "addtask"} {
		r.Register(&stubCommand{name: name})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Get("done")
	}
}
