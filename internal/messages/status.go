package messages

import "fmt"

func StatusHeader(dateStr string) string { return fmt.Sprintf(loc.Status.Header, dateStr) }
func StatusPoints(todayPts, totalPts int) string { return fmt.Sprintf(loc.Status.Points, todayPts, totalPts) }
func StatusStreak(streak int) string { return fmt.Sprintf(loc.Status.Streak, streak) }
func StatusPendingTasks(count int) string { return fmt.Sprintf(loc.Status.PendingTasks, count) }
func StatusWaterWithNext(current, goal int, nextIn string) string { return fmt.Sprintf(loc.Status.WaterWithNext, current, goal, nextIn) }
func StatusWater(current, goal int) string { return fmt.Sprintf(loc.Status.Water, current, goal) }
func StatusExerciseInProgress(name, timeLeft string) string { return fmt.Sprintf(loc.Status.ExerciseInProgress, name, timeLeft) }
func StatusExerciseCompleting(name string) string { return fmt.Sprintf(loc.Status.ExerciseCompleting, name) }
func StatusExerciseDone(name, timeStr string, duration int) string { return fmt.Sprintf(loc.Status.ExerciseDone, name, timeStr, duration) }
func StatusExercisePending(name, timeStr string, duration int) string { return fmt.Sprintf(loc.Status.ExercisePending, name, timeStr, duration) }
func StatusPomodoro(current, total int, phase, elapsed string) string { return fmt.Sprintf(loc.Status.Pomodoro, current, total, phase, elapsed) }
