package commands

import (
	"context"
	"testing"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
	"github.com/stretchr/testify/require"
)

func TestEscapeMD(t *testing.T) {
	c := require.New(t)

	c.Equal("hello", escapeMD("hello"))
	c.Equal("no\\_special", escapeMD("no_special"))
	c.Equal("\\*bold\\*", escapeMD("*bold*"))
	c.Equal("\\`code\\`", escapeMD("`code`"))
	c.Equal("\\[link]", escapeMD("[link]"))
	c.Equal("\\_\\*\\`\\[all]\\`\\*\\_", escapeMD("_*`[all]`*_"))
	c.Equal("", escapeMD(""))
}

func TestEscapeMarkdown(t *testing.T) {
	c := require.New(t)

	c.Equal("hello", escapeMarkdown("hello"))
	c.Equal("test\\.txt", escapeMarkdown("test.txt"))
	c.Equal("a\\!b", escapeMarkdown("a!b"))
	c.Equal("\\~strike\\~", escapeMarkdown("~strike~"))
	c.Equal("", escapeMarkdown(""))

	// all V2 special chars
	for _, ch := range []byte{'_', '*', '[', ']', '(', ')', '~', '`', '>', '#', '+', '-', '=', '|', '{', '}', '.', '!'} {
		result := escapeMarkdown(string(ch))
		c.Equal("\\"+string(ch), result, "char %q not escaped", string(ch))
	}
}

func TestTruncate(t *testing.T) {
	c := require.New(t)

	c.Equal("short", truncate("short", 10))
	c.Equal("exact", truncate("exact", 5))
	c.Equal("hel…", truncate("hello world", 4))
	c.Equal("", truncate("", 5))
}

func TestTaskLine_NoDue(t *testing.T) {
	c := require.New(t)
	task := &domain.Task{Title: "Buy milk", Points: 10}
	line := taskLine(1, task, time.UTC)
	c.Contains(line, "*1.*")
	c.Contains(line, "Buy milk")
	c.Contains(line, "10 pts")
	c.Contains(line, "⏳")
	c.NotContains(line, "⏰")
}

func TestTaskLine_WithDue_Future(t *testing.T) {
	c := require.New(t)
	due := time.Now().Add(1 * time.Hour)
	task := &domain.Task{Title: "Call dentist", Points: 5, DueAt: &due}
	line := taskLine(2, task, time.UTC)
	c.Contains(line, "*2.*")
	c.Contains(line, "⏰")
	c.Contains(line, "⏳") // not overdue
}

func TestTaskLine_WithDue_Overdue(t *testing.T) {
	c := require.New(t)
	due := time.Now().Add(-1 * time.Hour)
	task := &domain.Task{Title: "Overdue task", Points: 20, DueAt: &due}
	line := taskLine(3, task, time.UTC)
	c.Contains(line, "🚨")
}

func TestTaskLine_EscapesTitle(t *testing.T) {
	c := require.New(t)
	task := &domain.Task{Title: "*bold_injection*", Points: 5}
	line := taskLine(1, task, time.UTC)
	c.Contains(line, "\\*bold\\_injection\\*")
}

type mockTaskSvc struct {
	tasks []*domain.Task
	err   error
}

func (m *mockTaskSvc) ListPendingTasks(_ context.Context, _ int64) ([]*domain.Task, error) {
	return m.tasks, m.err
}

// Satisfy the full TaskService interface (only ListPendingTasks is used by resolveTaskID)
func (m *mockTaskSvc) CreateTask(context.Context, services.CreateTaskInput) (*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) CompleteTask(context.Context, int64, int64) (*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) DeleteTask(context.Context, int64, int64) error { return nil }
func (m *mockTaskSvc) FindDueAndUnreminded(context.Context) ([]*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) MarkReminded(context.Context, int64) error { return nil }
func (m *mockTaskSvc) SnoozeTask(context.Context, int64, int64) error { return nil }
func (m *mockTaskSvc) MarkNagged(context.Context, int64) error { return nil }
func (m *mockTaskSvc) MarkOverdue(context.Context, int64) error { return nil }
func (m *mockTaskSvc) FindNaggable(context.Context, time.Duration, int, time.Duration) ([]*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) FindPendingRecurringOverdue(context.Context) ([]*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) ResetNagCycle(context.Context, int64) error                          { return nil }
func (m *mockTaskSvc) FailTask(context.Context, int64, int64) error { return nil }
func (m *mockTaskSvc) ListAllTasks(context.Context, int64) ([]*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) ReopenTask(context.Context, int64, int64) (*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) FindByID(context.Context, int64) (*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) ListRecentlyCompleted(context.Context, int64, int, time.Time) ([]*domain.Task, error) { return nil, nil }
func (m *mockTaskSvc) SetLastMessageID(context.Context, int64, int) error  { return nil }
func (m *mockTaskSvc) ClearLastMessageID(context.Context, int64) error     { return nil }

func TestResolveTaskID(t *testing.T) {
	c := require.New(t)
	ctx := context.Background()
	svc := &mockTaskSvc{
		tasks: []*domain.Task{
			{ID: 42}, {ID: 99}, {ID: 7},
		},
	}

	id, err := resolveTaskID(ctx, svc, 1, "1")
	c.NoError(err)
	c.Equal(int64(42), id)

	id, err = resolveTaskID(ctx, svc, 1, "3")
	c.NoError(err)
	c.Equal(int64(7), id)
}

func TestResolveTaskID_InvalidPosition(t *testing.T) {
	c := require.New(t)
	ctx := context.Background()
	svc := &mockTaskSvc{tasks: []*domain.Task{{ID: 1}}}

	_, err := resolveTaskID(ctx, svc, 1, "0")
	c.Error(err)

	_, err = resolveTaskID(ctx, svc, 1, "-1")
	c.Error(err)

	_, err = resolveTaskID(ctx, svc, 1, "abc")
	c.Error(err)

	_, err = resolveTaskID(ctx, svc, 1, "5")
	c.Error(err)
	c.Contains(err.Error(), "no task at position 5")
}

func BenchmarkEscapeMD(b *testing.B) {
	s := "Hello *world* _with_ `special` [chars] and more text"
	for i := 0; i < b.N; i++ {
		escapeMD(s)
	}
}

func BenchmarkEscapeMarkdown(b *testing.B) {
	s := "Hello *world* _with_ `special` [chars](link) and more.text!"
	for i := 0; i < b.N; i++ {
		escapeMarkdown(s)
	}
}

func BenchmarkTruncate_Short(b *testing.B) {
	for i := 0; i < b.N; i++ {
		truncate("short", 10)
	}
}

func BenchmarkTruncate_Long(b *testing.B) {
	s := "this is a very long string that needs to be truncated somewhere in the middle"
	for i := 0; i < b.N; i++ {
		truncate(s, 20)
	}
}
