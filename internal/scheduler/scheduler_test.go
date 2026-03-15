package scheduler

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/stretchr/testify/require"
)

func TestScheduler_Register(t *testing.T) {
	c := require.New(t)
	s := New(10)
	err := s.Register("test_job", "* * * * *", func(_ context.Context) {})
	c.NoError(err)
	c.Equal(1, s.Len())
}

func TestScheduler_RegisterLimit(t *testing.T) {
	c := require.New(t)
	s := New(2)
	c.NoError(s.Register("a", "* * * * *", func(_ context.Context) {}))
	c.NoError(s.Register("b", "* * * * *", func(_ context.Context) {}))

	err := s.Register("c", "* * * * *", func(_ context.Context) {})
	c.Error(err)
	c.Contains(err.Error(), "limit reached")
}

func TestScheduler_RegisterInvalidCron(t *testing.T) {
	c := require.New(t)
	s := New(10)
	err := s.Register("bad", "not a cron", func(_ context.Context) {})
	c.Error(err)
}

func TestScheduler_Jobs(t *testing.T) {
	c := require.New(t)
	s := New(10)
	_ = s.Register("alpha", "0 8 * * *", func(_ context.Context) {})
	_ = s.Register("beta", "0 0 * * *", func(_ context.Context) {})

	jobs := s.Jobs()
	c.Len(jobs, 2)
	c.Equal("alpha", jobs[0].Name)
	c.Equal("0 8 * * *", jobs[0].Expr)
}

func TestScheduler_JobsReturnsSnapshot(t *testing.T) {
	c := require.New(t)
	s := New(10)
	_ = s.Register("x", "* * * * *", func(_ context.Context) {})

	jobs := s.Jobs()
	jobs[0].Name = "mutated"
	c.Equal("x", s.Jobs()[0].Name)
}

func TestScheduler_StartStop(t *testing.T) {
	c := require.New(t)
	var count int64

	s := New(10, cron.WithSeconds())
	_ = s.Register("counter", "* * * * * *", func(_ context.Context) {
		atomic.AddInt64(&count, 1)
	})

	ctx, cancel := context.WithCancel(context.Background())
	s.Start(ctx)
	time.Sleep(1500 * time.Millisecond)
	cancel()
	s.Stop()

	c.Greater(atomic.LoadInt64(&count), int64(0))
}

func TestScheduler_NoLimit(t *testing.T) {
	c := require.New(t)
	s := New(0)
	for i := 0; i < 20; i++ {
		c.NoError(s.Register("job", "* * * * *", func(_ context.Context) {}))
	}
}
