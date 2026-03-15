package jobs_test

import (
	"context"
	"errors"
	"testing"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/scheduler/jobs"
	"github.com/baiest/discipline/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestWeeklyReportJob_SendsToAllUsers(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{
		Users: []*domain.User{
			{ID: 1, TelegramID: 100, FirstName: "Alice"},
			{ID: 2, TelegramID: 200, FirstName: "Bob"},
		},
	}
	reportSvc := &testutil.MockReportService{
		Report: &domain.Report{FirstName: "Test", TotalPoints: 50},
	}

	job := jobs.WeeklyReportJob(sender, userSvc, reportSvc)
	job(context.Background())

	c.Len(sender.Sent, 2)
}

func TestWeeklyReportJob_UserListError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{Err: errors.New("fail")}

	job := jobs.WeeklyReportJob(sender, userSvc, &testutil.MockReportService{})
	job(context.Background())

	c.Empty(sender.Sent)
}

func TestWeeklyReportJob_ReportError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{}
	userSvc := &testutil.MockUserService{
		Users: []*domain.User{{ID: 1, TelegramID: 100}},
	}
	reportSvc := &testutil.MockReportService{Err: errors.New("fail")}

	job := jobs.WeeklyReportJob(sender, userSvc, reportSvc)
	job(context.Background())

	c.Empty(sender.Sent)
}

func TestWeeklyReportJob_SendError(t *testing.T) {
	c := require.New(t)
	sender := &testutil.MockSender{SendErr: errors.New("send fail")}
	userSvc := &testutil.MockUserService{
		Users: []*domain.User{{ID: 1, TelegramID: 100}},
	}
	reportSvc := &testutil.MockReportService{
		Report: &domain.Report{FirstName: "Test"},
	}

	job := jobs.WeeklyReportJob(sender, userSvc, reportSvc)
	job(context.Background()) // should not panic
	c.Len(sender.Sent, 1)
}
