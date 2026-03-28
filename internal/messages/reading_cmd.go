package messages

import "fmt"

func ReadingAddUsage() string     { return loc.ReadingCmd.AddUsage }
func ReadingRemoveUsage() string  { return loc.ReadingCmd.RemoveUsage }
func ReadingEnableUsage() string  { return loc.ReadingCmd.EnableUsage }
func ReadingDisableUsage() string { return loc.ReadingCmd.DisableUsage }
func ReadingUsageGeneral() string { return loc.ReadingCmd.UsageGeneral }
func ReadingNoSessions() string   { return loc.ReadingCmd.NoSessions }
func ReadingListHeader() string   { return loc.ReadingCmd.ListHeader }
func ReadingListFooter() string   { return loc.ReadingCmd.ListFooter }
func ReadingErrInvalidTime() string     { return loc.ReadingCmd.ErrInvalidTime }
func ReadingSkippedToday() string       { return loc.ReadingCmd.SkippedToday }
func ReadingSessionEnabled(name string) string  { return fmt.Sprintf(loc.ReadingCmd.SessionEnabled, name) }
func ReadingSessionDisabled(name string) string { return fmt.Sprintf(loc.ReadingCmd.SessionDisabled, name) }
func ReadingSessionAdded(name, timeStr string) string { return fmt.Sprintf(loc.ReadingCmd.SessionAdded, name, timeStr) }
func ReadingSessionRemoved(name string) string { return fmt.Sprintf(loc.ReadingCmd.SessionRemoved, name) }
func ReadingSessionStarted(name string, duration int) string { return fmt.Sprintf(loc.ReadingCmd.SessionStarted, name, duration) }

const (
	ReadingSessionEnabledIcon  = "✅"
	ReadingSessionDisabledIcon = "🔕"
)

func ReadingErrInvalidSession() string  { return loc.ReadingCmd.ErrInvalidSession }
func ReadingErrSessionNotFound() string { return loc.ReadingCmd.ErrSessionNotFound }
func ReadingErrGeneric() string         { return loc.ReadingCmd.ErrGeneric }
func ReadingGoToast() string            { return loc.ReadingCmd.GoToast }
func ReadingSeeYouToast() string        { return loc.ReadingCmd.SeeYouToast }
