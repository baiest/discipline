package messages

import (
	"fmt"
	"math/rand"
)

var taskReminderPool = []string{
	"⏰ *Time's up!*\n\n%s",
	"🔔 *Reminder!*\n\n%s",
	"👀 *Hey, this is due now:*\n\n%s",
	"📌 *Don't forget:*\n\n%s",
	"⚡ *This one's on you:*\n\n%s",
	"🎯 *Focus time:*\n\n%s",
	"🚨 *Due now:*\n\n%s",
	"💥 *Get on it:*\n\n%s",
	"🏃 *Go go go:*\n\n%s",
	"✅ *Ready to knock this out?*\n\n%s",
}

// TaskReminder returns a random due-time reminder for a task.
func TaskReminder(title string) string {
	tpl := taskReminderPool[rand.Intn(len(taskReminderPool))]
	return fmt.Sprintf(tpl, title)
}

// DailyReminder is an alias for GoodMorning — kept for call-site compatibility.
func DailyReminder(name string, pendingCount int) string {
	return GoodMorning(name, pendingCount)
}
