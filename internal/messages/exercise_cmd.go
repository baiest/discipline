package messages

import "fmt"

func ExerciseAddUsage() string     { return loc.ExerciseCmd.AddUsage }
func ExerciseRemoveUsage() string  { return loc.ExerciseCmd.RemoveUsage }
func ExerciseEnableUsage() string  { return loc.ExerciseCmd.EnableUsage }
func ExerciseDisableUsage() string { return loc.ExerciseCmd.DisableUsage }
func ExerciseUsageGeneral() string { return loc.ExerciseCmd.UsageGeneral }
func ExerciseNoSessions() string   { return loc.ExerciseCmd.NoSessions }
func ExerciseListHeader() string   { return loc.ExerciseCmd.ListHeader }
func ExerciseListFooter() string   { return loc.ExerciseCmd.ListFooter }
func ExerciseErrInvalidTime() string     { return loc.ExerciseCmd.ErrInvalidTime }
func ExerciseErrInvalidDuration() string { return loc.ExerciseCmd.ErrInvalidDuration }
func ExerciseSkippedToday() string       { return loc.ExerciseCmd.SkippedToday }
func ExerciseSessionEnabled(name string) string  { return fmt.Sprintf(loc.ExerciseCmd.SessionEnabled, name) }
func ExerciseSessionDisabled(name string) string { return fmt.Sprintf(loc.ExerciseCmd.SessionDisabled, name) }
func ExerciseSessionAdded(name, timeStr string, duration int) string { return fmt.Sprintf(loc.ExerciseCmd.SessionAdded, name, timeStr, duration) }
func ExerciseSessionRemoved(name string) string { return fmt.Sprintf(loc.ExerciseCmd.SessionRemoved, name) }
func ExerciseSessionStarted(name string, duration int) string { return fmt.Sprintf(loc.ExerciseCmd.SessionStarted, name, duration) }

const (
	ExerciseSessionEnabledIcon  = "✅"
	ExerciseSessionDisabledIcon = "🔕"
)

func ExerciseErrInvalidSession() string  { return loc.ExerciseCmd.ErrInvalidSession }
func ExerciseErrSessionNotFound() string { return loc.ExerciseCmd.ErrSessionNotFound }
func ExerciseErrGeneric() string         { return loc.ExerciseCmd.ErrGeneric }
func ExerciseGoToast() string            { return loc.ExerciseCmd.GoToast }
func ExerciseSeeYouToast() string        { return loc.ExerciseCmd.SeeYouToast }
