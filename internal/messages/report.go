package messages

import "fmt"

func WeeklyReport(name string, totalPts, weekPts, streak, done, pending, overdue, water, exercise, pomodoro int) string {
	return fmt.Sprintf(loc.Report.Weekly, name, totalPts, weekPts, streak, done, pending, overdue, water, exercise, pomodoro)
}

func WeeklyReportJob(name string, totalPts, weekPts, streak, done, pending, overdue int) string {
	return fmt.Sprintf(loc.Report.WeeklyJob, name, totalPts, weekPts, streak, done, pending, overdue)
}
