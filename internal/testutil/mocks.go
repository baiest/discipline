package testutil

import (
	"context"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
)

// --- Sender mock ---

type MockSender struct {
	mu        sync.Mutex
	Sent      []tgbotapi.Chattable
	Callbacks []string
	SendErr   error
	AnswerErr error
}

func (m *MockSender) Send(_ context.Context, c tgbotapi.Chattable) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Sent = append(m.Sent, c)
	return m.SendErr
}

func (m *MockSender) SendMessage(_ context.Context, c tgbotapi.Chattable) (tgbotapi.Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Sent = append(m.Sent, c)
	return tgbotapi.Message{}, m.SendErr
}

func (m *MockSender) AnswerCallback(_ context.Context, callbackID, text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Callbacks = append(m.Callbacks, callbackID+":"+text)
	return m.AnswerErr
}

// --- UserService mock ---

type MockUserService struct {
	User  *domain.User
	Users []*domain.User
	Err   error
}

func (m *MockUserService) GetOrCreate(_ context.Context, _ int64, _, _ string) (*domain.User, error) {
	return m.User, m.Err
}
func (m *MockUserService) GetByTelegramID(_ context.Context, _ int64) (*domain.User, error) {
	return m.User, m.Err
}
func (m *MockUserService) GetByID(_ context.Context, _ int64) (*domain.User, error) {
	return m.User, m.Err
}
func (m *MockUserService) AllUsers(_ context.Context) ([]*domain.User, error) {
	return m.Users, m.Err
}

// --- TaskService mock ---

type MockTaskService struct {
	PendingTasks     []*domain.Task
	AllTasks         []*domain.Task
	DueTasks         []*domain.Task
	NaggableList     []*domain.Task
	CompletedTask    *domain.Task
	CreatedTask      *domain.Task
	FoundTask        *domain.Task
	RecentlyCompleted []*domain.Task

	CompleteErr error
	CreateErr   error
	DeleteErr   error
	FailErr     error
	ListErr     error
	DueErr      error
	RemindErr   error
	NagErr      error
	OverdueErr  error
	SnoozeErr   error
	FindErr     error

	RemindedIDs []int64
	NaggedIDs   []int64
	OverdueIDs  []int64
}

func (m *MockTaskService) CreateTask(_ context.Context, _ services.CreateTaskInput) (*domain.Task, error) {
	return m.CreatedTask, m.CreateErr
}
func (m *MockTaskService) CompleteTask(_ context.Context, _, _ int64) (*domain.Task, error) {
	return m.CompletedTask, m.CompleteErr
}
func (m *MockTaskService) DeleteTask(_ context.Context, _, _ int64) error {
	return m.DeleteErr
}
func (m *MockTaskService) FindDueAndUnreminded(_ context.Context) ([]*domain.Task, error) {
	return m.DueTasks, m.DueErr
}
func (m *MockTaskService) MarkReminded(_ context.Context, id int64) error {
	m.RemindedIDs = append(m.RemindedIDs, id)
	return m.RemindErr
}
func (m *MockTaskService) SnoozeTask(_ context.Context, _, _ int64) error {
	return m.SnoozeErr
}
func (m *MockTaskService) MarkNagged(_ context.Context, id int64) error {
	m.NaggedIDs = append(m.NaggedIDs, id)
	return m.NagErr
}
func (m *MockTaskService) MarkOverdue(_ context.Context, id int64) error {
	m.OverdueIDs = append(m.OverdueIDs, id)
	return m.OverdueErr
}
func (m *MockTaskService) FindNaggable(_ context.Context, _ time.Duration, _ int, _ time.Duration) ([]*domain.Task, error) {
	return m.NaggableList, m.ListErr
}
func (m *MockTaskService) FindPendingRecurringOverdue(_ context.Context) ([]*domain.Task, error) {
	return m.NaggableList, m.ListErr
}
func (m *MockTaskService) ResetNagCycle(_ context.Context, _ int64) error { return nil }
func (m *MockTaskService) FailTask(_ context.Context, _, _ int64) error {
	return m.FailErr
}
func (m *MockTaskService) ListPendingTasks(_ context.Context, _ int64) ([]*domain.Task, error) {
	return m.PendingTasks, m.ListErr
}
func (m *MockTaskService) ListAllTasks(_ context.Context, _ int64) ([]*domain.Task, error) {
	return m.AllTasks, m.ListErr
}
func (m *MockTaskService) ReopenTask(_ context.Context, _, _ int64) (*domain.Task, error) {
	return m.CompletedTask, m.CompleteErr
}
func (m *MockTaskService) FindByID(_ context.Context, _ int64) (*domain.Task, error) {
	return m.FoundTask, m.FindErr
}
func (m *MockTaskService) ListRecentlyCompleted(_ context.Context, _ int64, _ int, _ time.Time) ([]*domain.Task, error) {
	return m.RecentlyCompleted, m.ListErr
}
func (m *MockTaskService) SetLastMessageID(_ context.Context, _ int64, _ int) error { return nil }
func (m *MockTaskService) ClearLastMessageID(_ context.Context, _ int64) error      { return nil }

// --- PointsService mock ---

type PointsCall struct {
	UserID int64
	Points int
	Reason string
}

type MockPointsService struct {
	AwardCalls  []PointsCall
	DeductCalls []PointsCall
	AwardErr    error
	DeductErr   error
}

func (m *MockPointsService) AwardPoints(_ context.Context, userID int64, points int, reason string) error {
	m.AwardCalls = append(m.AwardCalls, PointsCall{userID, points, reason})
	return m.AwardErr
}
func (m *MockPointsService) DeductPoints(_ context.Context, userID int64, points int, reason string) error {
	m.DeductCalls = append(m.DeductCalls, PointsCall{userID, points, reason})
	return m.DeductErr
}

// --- ReportService mock ---

type MockReportService struct {
	Report *domain.Report
	Err    error
}

func (m *MockReportService) GenerateReport(_ context.Context, _ int64) (*domain.Report, error) {
	return m.Report, m.Err
}
func (m *MockReportService) GetDailyPoints(_ context.Context, _ int64, _ time.Time) (int, error) {
	return 0, m.Err
}

// --- HydrationService mock ---

type MockHydrationService struct{}

func (m *MockHydrationService) SetGoal(_ context.Context, _ int64, _ int) error { return nil }
func (m *MockHydrationService) DrinkGlass(_ context.Context, _ int64, _ string) (int, int, bool, error) {
	return 0, 0, false, nil
}
func (m *MockHydrationService) SnoozeReminder(_ context.Context, _ int64, _ int) error { return nil }
func (m *MockHydrationService) GetHabit(_ context.Context, _ int64) (*domain.HydrationHabit, error) {
	return nil, nil
}
func (m *MockHydrationService) FindDueReminders(_ context.Context) ([]*domain.HydrationHabit, error) {
	return nil, nil
}
func (m *MockHydrationService) SetNextRemindAt(_ context.Context, _ int64, _ time.Time) error {
	return nil
}

// --- ExerciseService mock ---

type MockExerciseService struct{}

func (m *MockExerciseService) AddSession(_ context.Context, _ int64, _, _ string, _ int) error {
	return nil
}
func (m *MockExerciseService) RemoveSession(_ context.Context, _ int64, _ string) error { return nil }
func (m *MockExerciseService) GetSession(_ context.Context, _ int64, _ string) (*domain.ExerciseSession, error) {
	return nil, nil
}
func (m *MockExerciseService) FindByID(_ context.Context, _ int64) (*domain.ExerciseSession, error) {
	return nil, nil
}
func (m *MockExerciseService) ListSessions(_ context.Context, _ int64) ([]*domain.ExerciseSession, error) {
	return nil, nil
}
func (m *MockExerciseService) FindAllEnabled(_ context.Context) ([]*domain.ExerciseSession, error) {
	return nil, nil
}
func (m *MockExerciseService) EnableSession(_ context.Context, _ int64, _ string) error  { return nil }
func (m *MockExerciseService) DisableSession(_ context.Context, _ int64, _ string) error { return nil }
func (m *MockExerciseService) MarkReminded(_ context.Context, _ int64) error              { return nil }
func (m *MockExerciseService) SnoozeReminder(_ context.Context, _ int64, _ int) error    { return nil }
func (m *MockExerciseService) SetNextRemindAt(_ context.Context, _ int64, _ time.Time) error { return nil }
func (m *MockExerciseService) StartSession(_ context.Context, _ int64) error              { return nil }
func (m *MockExerciseService) CompleteSession(_ context.Context, _ int64) error           { return nil }

// --- PomodoroService mock ---

type MockPomodoroService struct{}

func (m *MockPomodoroService) StartSession(_ context.Context, _, _ int64, _ int) (*domain.PomodoroSession, error) {
	return nil, nil
}
func (m *MockPomodoroService) StartFocus(_ context.Context, _, _ int64) (*domain.PomodoroSession, error) {
	return nil, nil
}
func (m *MockPomodoroService) StartBreak(_ context.Context, _ int64) (*domain.PomodoroSession, error) {
	return nil, nil
}
func (m *MockPomodoroService) AdvanceToWaiting(_ context.Context, _ int64) (*domain.PomodoroSession, error) {
	return nil, nil
}
func (m *MockPomodoroService) CompleteSession(_ context.Context, _ int64) (*domain.PomodoroSession, error) {
	return nil, nil
}
func (m *MockPomodoroService) FindActiveSession(_ context.Context, _ int64) (*domain.PomodoroSession, error) {
	return nil, nil
}
func (m *MockPomodoroService) FindFocusEndedBefore(_ context.Context, _ time.Time) ([]*domain.PomodoroSession, error) {
	return nil, nil
}
func (m *MockPomodoroService) FindBreaksEndedBefore(_ context.Context, _ time.Time) ([]*domain.PomodoroSession, error) {
	return nil, nil
}

// --- UserRepository mock ---

type MockUserRepo struct {
	User     *domain.User
	Users    []*domain.User
	FindErr  error
	CreateErr error
	UpdateErr error
	PointsErr error
	Created  []*domain.User
	Updated  []*domain.User
}

func (m *MockUserRepo) FindByTelegramID(_ context.Context, _ int64) (*domain.User, error) {
	return m.User, m.FindErr
}
func (m *MockUserRepo) FindByID(_ context.Context, _ int64) (*domain.User, error) {
	return m.User, m.FindErr
}
func (m *MockUserRepo) Create(_ context.Context, u *domain.User) error {
	m.Created = append(m.Created, u)
	u.ID = int64(len(m.Created))
	return m.CreateErr
}
func (m *MockUserRepo) Update(_ context.Context, u *domain.User) error {
	m.Updated = append(m.Updated, u)
	return m.UpdateErr
}
func (m *MockUserRepo) FindAll(_ context.Context) ([]*domain.User, error) {
	return m.Users, m.FindErr
}
func (m *MockUserRepo) AddPoints(_ context.Context, _ int64, _ int) error {
	return m.PointsErr
}
func (m *MockUserRepo) IncrementStreak(_ context.Context, _ int64) error                  { return nil }
func (m *MockUserRepo) ResetStreak(_ context.Context, _ int64) error                      { return nil }
func (m *MockUserRepo) FindByAuthUserID(_ context.Context, _ int64) (*domain.User, error) { return nil, nil }
func (m *MockUserRepo) SetAuthUserID(_ context.Context, _, _ int64) error                 { return nil }

// --- TaskRepository mock ---

type MockTaskRepo struct {
	Task       *domain.Task
	Tasks      []*domain.Task
	FindErr    error
	CreateErr  error
	UpdateErr  error
	DeleteErr  error
	CompleteOK bool
	CompleteErr error
	MarkErr    error
	Created    []*domain.Task
	Updated    []*domain.Task
}

func (m *MockTaskRepo) Create(_ context.Context, t *domain.Task) error {
	m.Created = append(m.Created, t)
	t.ID = int64(len(m.Created))
	return m.CreateErr
}
func (m *MockTaskRepo) FindByID(_ context.Context, _ int64) (*domain.Task, error) {
	return m.Task, m.FindErr
}
func (m *MockTaskRepo) FindByUserID(_ context.Context, _ int64) ([]*domain.Task, error) {
	return m.Tasks, m.FindErr
}
func (m *MockTaskRepo) FindPendingByUserID(_ context.Context, _ int64) ([]*domain.Task, error) {
	return m.Tasks, m.FindErr
}
func (m *MockTaskRepo) Update(_ context.Context, t *domain.Task) error {
	m.Updated = append(m.Updated, t)
	return m.UpdateErr
}
func (m *MockTaskRepo) Delete(_ context.Context, _ int64) error {
	return m.DeleteErr
}
func (m *MockTaskRepo) FindOverdue(_ context.Context, _ time.Time) ([]*domain.Task, error) {
	return m.Tasks, m.FindErr
}
func (m *MockTaskRepo) CompleteIfPending(_ context.Context, _, _ int64, _ time.Time, _ int) (bool, error) {
	return m.CompleteOK, m.CompleteErr
}
func (m *MockTaskRepo) FindDueAndUnreminded(_ context.Context, _ time.Time) ([]*domain.Task, error) {
	return m.Tasks, m.FindErr
}
func (m *MockTaskRepo) MarkReminded(_ context.Context, _ int64, _ time.Time) error {
	return m.MarkErr
}
func (m *MockTaskRepo) SnoozeTask(_ context.Context, _, _ int64, _ time.Time) error {
	return m.MarkErr
}
func (m *MockTaskRepo) FindNaggable(_ context.Context, _ time.Time, _ int, _ time.Time) ([]*domain.Task, error) {
	return m.Tasks, m.FindErr
}
func (m *MockTaskRepo) FindPendingRecurringOverdue(_ context.Context) ([]*domain.Task, error) {
	return m.Tasks, m.FindErr
}
func (m *MockTaskRepo) ResetNagCycle(_ context.Context, _ int64, _ time.Time) error { return nil }
func (m *MockTaskRepo) MarkNagged(_ context.Context, _ int64, _ time.Time) error {
	return m.MarkErr
}
func (m *MockTaskRepo) MarkOverdue(_ context.Context, _ int64) error {
	return m.MarkErr
}
func (m *MockTaskRepo) MarkFailed(_ context.Context, _, _ int64) error {
	return m.MarkErr
}
func (m *MockTaskRepo) ReviveOverdue(_ context.Context) (int64, error) {
	return 0, m.MarkErr
}
func (m *MockTaskRepo) ReopenIfDone(_ context.Context, _, _ int64) (bool, error) {
	return true, m.MarkErr
}
func (m *MockTaskRepo) FindCompletedByUserID(_ context.Context, _ int64, _ int, _ time.Time) ([]*domain.Task, error) {
	return m.Tasks, m.FindErr
}
func (m *MockTaskRepo) FindExistingOverdue(_ context.Context) ([]*domain.Task, error) {
	return m.Tasks, m.FindErr
}
func (m *MockTaskRepo) SetLastMessageID(_ context.Context, _ int64, _ int) error  { return nil }
func (m *MockTaskRepo) ClearLastMessageID(_ context.Context, _ int64) error       { return nil }

// --- ProgressRepository mock ---

type MockProgressRepo struct {
	Entries   []*domain.Progress
	Sum       int
	FindErr   error
	CreateErr error
	SumErr    error
	Created   []*domain.Progress
}

func (m *MockProgressRepo) Create(_ context.Context, p *domain.Progress) error {
	m.Created = append(m.Created, p)
	p.ID = int64(len(m.Created))
	return m.CreateErr
}
func (m *MockProgressRepo) FindByUserID(_ context.Context, _ int64) ([]*domain.Progress, error) {
	return m.Entries, m.FindErr
}
func (m *MockProgressRepo) FindByUserIDSince(_ context.Context, _ int64, _ time.Time) ([]*domain.Progress, error) {
	return m.Entries, m.FindErr
}
func (m *MockProgressRepo) SumPointsByUserIDSince(_ context.Context, _ int64, _ time.Time) (int, error) {
	return m.Sum, m.SumErr
}
func (m *MockProgressRepo) FindUsersWithTaskCompletionSince(_ context.Context, _ time.Time) ([]int64, error) {
	return nil, nil
}
func (m *MockProgressRepo) CountTaskCompletionsByUserSince(_ context.Context, _ time.Time) (map[int64]int, error) {
	return nil, nil
}
