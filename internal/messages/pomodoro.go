package messages

import "fmt"

func PomodoroUsage(minMinutes int) string { return fmt.Sprintf(loc.Pomodoro.Usage, minMinutes) }
func PomodoroUsageGeneral() string        { return loc.Pomodoro.UsageGeneral }
func PomodoroSessionStarted(blocks, focusMin, breakMin, totalMin, points int) string {
	return fmt.Sprintf(loc.Pomodoro.SessionStarted, blocks, focusMin, breakMin, totalMin, points)
}
func PomodoroFocusBlock(current, total, minutes int) string {
	return fmt.Sprintf(loc.Pomodoro.FocusBlock, current, total, minutes)
}
func PomodoroBreakTime(currentBlock, totalBlocks, breakMin int) string {
	return fmt.Sprintf(loc.Pomodoro.BreakTime, currentBlock, totalBlocks, breakMin)
}
func PomodoroNextBlock(current, total, workMin int) string {
	return fmt.Sprintf(loc.Pomodoro.NextBlock, current, total, workMin)
}
func PomodoroSessionComplete(totalBlocks, points int) string {
	return fmt.Sprintf(loc.Pomodoro.SessionComplete, totalBlocks, points)
}
func PomodoroFocusToast() string { return loc.Pomodoro.FocusToast }
func PomodoroErrInvalid() string { return loc.Pomodoro.ErrInvalid }
