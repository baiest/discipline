package messages

import "errors"

// ErrUnknownCommand is a sentinel returned when no command matches the given name.
var ErrUnknownCommand = errors.New("unknown command")

func ErrInvalidTaskID() string     { return loc.Errors.InvalidTaskID }
func ErrCouldNotComplete() string  { return loc.Errors.CouldNotComplete }
func ErrCouldNotDelete() string    { return loc.Errors.CouldNotDelete }
func ErrGeneric() string           { return loc.Errors.Generic }
func ErrUnknownCommandMsg() string { return loc.Errors.UnknownCommand }
