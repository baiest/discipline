package messages

import "fmt"

// StatusHeader returns the status message header line.
func StatusHeader(dateStr string) string {
	return fmt.Sprintf("📊 *Status — %s*\n\n", dateStr)
}

// StatusPoints returns the points line.
func StatusPoints(todayPts, totalPts int) string {
	return fmt.Sprintf("🏆 Today: *+%d pts*  |  Total: *%d pts*\n", todayPts, totalPts)
}

// StatusStreak returns the streak line.
func StatusStreak(streak int) string {
	return fmt.Sprintf("🔥 Streak: *%d days*\n", streak)
}

// StatusPendingTasks returns the pending tasks count line.
func StatusPendingTasks(count int) string {
	return fmt.Sprintf("📋 Pending tasks: *%d*\n", count)
}

// StatusWaterWithNext returns the water line when a next reminder is scheduled.
func StatusWaterWithNext(current, goal int, nextIn string) string {
	return fmt.Sprintf("💧 Water: *%d/%d glasses* (next in %s)\n", current, goal, nextIn)
}

// StatusWater returns the water line without a next reminder.
func StatusWater(current, goal int) string {
	return fmt.Sprintf("💧 Water: *%d/%d glasses*\n", current, goal)
}

// StatusExerciseInProgress returns the exercise line when a session is in progress.
func StatusExerciseInProgress(name, timeLeft string) string {
	return fmt.Sprintf("🏃 %s: *in progress* (%s left)\n", name, timeLeft)
}

// StatusExerciseCompleting returns the exercise line when a session is finishing.
func StatusExerciseCompleting(name string) string {
	return fmt.Sprintf("🏃 %s: *completing...*\n", name)
}

// StatusExerciseDone returns the exercise line when a session is already done today.
func StatusExerciseDone(name, timeStr string, duration int) string {
	return fmt.Sprintf("🏃 %s: *%s, %d min* ✅\n", name, timeStr, duration)
}

// StatusExercisePending returns the exercise line for a pending session.
func StatusExercisePending(name, timeStr string, duration int) string {
	return fmt.Sprintf("🏃 %s: *%s* (%d min)\n", name, timeStr, duration)
}

// StatusPomodoro returns the pomodoro status line.
func StatusPomodoro(current, total int, phase, elapsed string) string {
	return fmt.Sprintf("🍅 Pomodoro: *%d/%d* (%s, %s elapsed)\n", current, total, phase, elapsed)
}
