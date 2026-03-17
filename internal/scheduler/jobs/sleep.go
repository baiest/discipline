package jobs

import "time"

// inSleepWindow reports whether t falls inside the sleep window defined by
// sleepStartHour and sleepEndHour (evaluated in loc). The window may wrap
// around midnight (e.g., start=22, end=7).
func inSleepWindow(t time.Time, loc *time.Location, sleepStartHour, sleepEndHour int) bool {
	h := t.In(loc).Hour()
	if sleepStartHour > sleepEndHour {
		// Window wraps around midnight: e.g., 22–7
		return h >= sleepStartHour || h < sleepEndHour
	}
	// Same-day window (unusual): e.g., 0–6
	return h >= sleepStartHour && h < sleepEndHour
}

// skipSleepHours advances t to the start of the next waking period if t falls
// inside the sleep window. Otherwise it returns t unchanged.
func skipSleepHours(t time.Time, loc *time.Location, sleepStartHour, sleepEndHour int) time.Time {
	if !inSleepWindow(t, loc, sleepStartHour, sleepEndHour) {
		return t
	}
	local := t.In(loc)
	// If we're past sleepStart (pre-midnight), wake-up is the next calendar day.
	// If we're before sleepEnd (post-midnight), wake-up is the same calendar day.
	wakeDay := local
	if local.Hour() >= sleepStartHour {
		wakeDay = local.AddDate(0, 0, 1)
	}
	wake := time.Date(wakeDay.Year(), wakeDay.Month(), wakeDay.Day(), sleepEndHour, 0, 0, 0, loc)
	return wake.UTC()
}
