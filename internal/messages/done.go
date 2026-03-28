package messages

import "fmt"

func DoneCompleted(title string, points int) string { return fmt.Sprintf(loc.Done.Completed, title, points) }
func DoneUndone(title string, points int) string    { return fmt.Sprintf(loc.Done.Undone, title, points) }
func DoneUndoExpired(minutes int) string            { return fmt.Sprintf(loc.Done.UndoExpired, minutes) }
func DoneUsage() string               { return loc.Done.Usage }
func DoneTaskDone() string            { return loc.Done.TaskDone }
func DoneUndoneToast() string         { return loc.Done.UndoneToast }
func DoneCancelled() string           { return loc.Done.Cancelled }
func DoneCancelledToast() string      { return loc.Done.CancelledToast }
func DoneErrNotFound() string         { return loc.Done.ErrNotFound }
func DoneErrCouldNotUndo() string     { return loc.Done.ErrCouldNotUndo }
func DoneErrNotYours() string         { return loc.Done.ErrNotYours }
func DoneErrTaskNotFound() string     { return loc.Done.ErrTaskNotFound }
func DoneErrInvalidID() string        { return loc.Done.ErrInvalidID }
func DoneErrCouldNotComplete() string { return loc.Done.ErrCouldNotComplete }
