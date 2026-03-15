package commands

import (
	"context"
	"errors"
	"testing"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestReportCommand_Name(t *testing.T) {
	c := require.New(t)
	cmd := NewReportCommand(&testutil.MockSender{}, &testutil.MockUserService{}, &testutil.MockReportService{})
	c.Equal("report", cmd.Name())
}

func TestReportCommand_Execute(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{User: &domain.User{ID: 1}}
	reportSvc := &testutil.MockReportService{Report: &domain.Report{
		FirstName: "Test", TotalPoints: 100, Streak: 5,
		WeeklyPoints: 42, TasksDone: 3, TasksPending: 1, TasksOverdue: 0,
	}}
	cmd := NewReportCommand(sender, userSvc, reportSvc)

	err := cmd.Execute(context.Background(), makeUpdate(1, "t", "Test", "/report"))
	c.NoError(err)
	c.Len(sender.Sent, 1)
}

func TestReportCommand_UserError(t *testing.T) {
	c := require.New(t)
	cmd := NewReportCommand(&testutil.MockSender{},
		&testutil.MockUserService{Err: errors.New("fail")},
		&testutil.MockReportService{},
	)
	err := cmd.Execute(context.Background(), makeUpdate(1, "", "", "/report"))
	c.Error(err)
}

func TestReportCommand_ReportError(t *testing.T) {
	c := require.New(t)
	cmd := NewReportCommand(&testutil.MockSender{},
		&testutil.MockUserService{User: &domain.User{ID: 1}},
		&testutil.MockReportService{Err: errors.New("fail")},
	)
	err := cmd.Execute(context.Background(), makeUpdate(1, "", "", "/report"))
	c.Error(err)
}
