package messages

import "fmt"

func WaterUsage() string { return loc.Water.Usage }
func WaterGoalSet(glasses int) string { return fmt.Sprintf(loc.Water.GoalSet, glasses, glasses*250) }
func WaterGlassLogged(current, goal int) string { return fmt.Sprintf(loc.Water.GlassLogged, current, goal) }
func WaterGoalComplete(current, goal int) string { return fmt.Sprintf(loc.Water.GoalComplete, current, goal) }
func WaterCallbackGlassLogged(current, goal int) string { return fmt.Sprintf(loc.Water.CallbackGlassLogged, current, goal) }
func WaterCallbackGoalComplete(current, goal int) string { return WaterGoalComplete(current, goal) }
func WaterDrankToast(current, goal int) string { return fmt.Sprintf(loc.Water.DrankToast, current, goal) }
func WaterReminderToast() string    { return loc.Water.ReminderToast }
func WaterErrInvalidNumber() string { return loc.Water.ErrInvalidNumber }
func WaterErrTracking() string      { return loc.Water.ErrTracking }
func WaterErrGeneric() string       { return loc.Water.ErrGeneric }
