package messages

import (
	"fmt"
	"math/rand"
)

// ── Morning pools ────────────────────────────────────────────────────────────

var morningWithTasks = []string{
	"☀️ *Good morning, %s!*\n\nA new day, a new chance to crush it 💪\nYou have *%d* task(s) waiting — let's get after it! Use /tasks to see them.",
	"🌅 *Rise and shine, %s!*\n\nToday is your day. You've got *%d* task(s) on the board — pick one and start. Small steps win. 🚀",
	"⚡ *Morning, %s!*\n\n*%d* task(s) are waiting for you. Every one you finish today is a vote for the person you want to become. 🏆",
	"🌞 *Hey %s, good morning!*\n\nYou have *%d* task(s) pending. Champions don't wait for motivation — they take action and motivation follows. Let's go!",
	"🔥 *Wake up, %s!*\n\n*%d* task(s) on your list today. Discipline beats talent every time. Show up and make it happen. 💯",
}

var morningNoTasks = []string{
	"☀️ *Good morning, %s!*\n\nYour task list is clean! 🎉 Enjoy the momentum — or add a new challenge with /addtask.",
	"🌅 *Morning, %s!*\n\nNo pending tasks — you're on top of things! Keep that streak going. 🔥",
	"✨ *Good morning, %s!*\n\nInbox zero on tasks! You've earned a great start today. Keep building those habits 💪",
}

// GoodMorning returns a random motivational good morning message.
// pendingCount = 0 returns a congratulatory clean-slate message.
func GoodMorning(name string, pendingCount int) string {
	if pendingCount == 0 {
		tpl := morningNoTasks[rand.Intn(len(morningNoTasks))]
		return fmt.Sprintf(tpl, name)
	}
	tpl := morningWithTasks[rand.Intn(len(morningWithTasks))]
	return fmt.Sprintf(tpl, name, pendingCount)
}

// ── Night pools ──────────────────────────────────────────────────────────────

var nightWithPending = []string{
	"🌙 *Good night, %s!*\n\nYou earned *%d pts* today 🏆 — great work!\n*%d* task(s) are still pending, but tomorrow is a fresh opportunity. Rest well 😴",
	"🌙 *Time to rest, %s!*\n\n*+%d pts* today — every point counts! 💪\nYou still have *%d* task(s) waiting. They'll be there tomorrow, and so will you. Sleep well ⭐",
	"🌙 *Good night, %s!*\n\nToday you banked *%d pts* 💰\n*%d* task(s) left undone — don't stress, reset tonight and come back stronger. 🔋",
}

var nightNoPending = []string{
	"🌙 *Good night, %s!*\n\nYou absolutely crushed it today — *%d pts* earned and all tasks done! 🎉 Rest easy, you deserve it. 😴",
	"🌙 *Perfect day, %s!*\n\n*%d pts* in the bank and a clean task list! You're building something great. Sweet dreams 🌟",
	"🌙 *Night, %s!*\n\n*%d pts* today and zero pending tasks — elite level 🏆 Rest up, tomorrow you do it again. 💤",
}

var nightNoPendingNoPoints = []string{
	"🌙 *Good night, %s!*\n\nTomorrow is a new canvas. Rest well and come back ready to earn points and knock out tasks 💪 Sweet dreams. 😴",
	"🌙 *Rest up, %s!*\n\nEvery great streak starts somewhere. Tomorrow, open /tasks and take the first step 🚀 Good night!",
}

// GoodNight returns a random motivational good night message with a daily summary.
// dailyPoints = 0 and pendingCount = 0 triggers the encouragement-only variant.
func GoodNight(name string, pendingCount, dailyPoints int) string {
	if pendingCount == 0 {
		if dailyPoints == 0 {
			tpl := nightNoPendingNoPoints[rand.Intn(len(nightNoPendingNoPoints))]
			return fmt.Sprintf(tpl, name)
		}
		tpl := nightNoPending[rand.Intn(len(nightNoPending))]
		return fmt.Sprintf(tpl, name, dailyPoints)
	}
	tpl := nightWithPending[rand.Intn(len(nightWithPending))]
	return fmt.Sprintf(tpl, name, dailyPoints, pendingCount)
}
