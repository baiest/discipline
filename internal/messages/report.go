package messages

import "fmt"

// WeeklyReport returns the formatted weekly report message.
func WeeklyReport(name string, totalPts, weekPts, streak, done, pending, overdue, water, exercise, pomodoro int) string {
	return fmt.Sprintf(
		"📈 *Weekly Report — %s*\n\n"+
			"🏆 Total: *%d pts*  |  This week: *+%d pts*\n"+
			"🔥 Streak: *%d days*\n"+
			"\n*Tasks this week:*\n"+
			"  ✅ Done: *%d*\n"+
			"  ⏳ Pending: *%d*\n"+
			"  ❗ Overdue: *%d*\n"+
			"\n*Habits this week:*\n"+
			"  💧 Water: *%d glasses*\n"+
			"  🏃 Exercise: *%d sessions*\n"+
			"  🍅 Pomodoro: *%d blocks*\n",
		name, totalPts, weekPts, streak, done, pending, overdue, water, exercise, pomodoro,
	)
}

// WeeklyReportJob returns the formatted weekly summary used by the scheduler job.
func WeeklyReportJob(name string, totalPts, weekPts, streak, done, pending, overdue int) string {
	return fmt.Sprintf(
		"📊 *Weekly Summary for %s*\n\n"+
			"🏆 Total Points: *%d*\n"+
			"📅 Points this week: *%d*\n"+
			"🔥 Streak: *%d days*\n\n"+
			"✅ Done: %d | ⏳ Pending: %d | ❗ Overdue: %d",
		name, totalPts, weekPts, streak, done, pending, overdue,
	)
}
