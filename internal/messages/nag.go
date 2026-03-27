package messages

import (
	"fmt"
	"math/rand"
)

// gentle — first nag, friendly but direct
var gentle = []string{
	"⏰ %s, still haven't started *%s*? Clock's ticking.",
	"👀 %s... *%s* is just sitting there waiting for you.",
	"📌 %s, you set this task for a reason. *%s* — go do it.",
	"🔔 Hey %s, *%s* isn't going to do itself.",
	"🤔 %s, you haven't touched *%s* yet. Everything okay?",
	"💭 %s, remember why you added *%s*. That reason still exists.",
	"🙃 %s, quick check-in — *%s* is still pending.",
}

// pressure — no more soft gloves
var pressure = []string{
	"😒 %s, *%s* is still undone. What's the hold up?",
	"⚡ %s, you said you'd do *%s*. Was that a lie to yourself?",
	"😐 %s... *%s*. Still. Not. Done.",
	"🫵 %s, you keep skipping *%s*. That's a pattern. Fix it.",
	"💀 %s, procrastination has a cost. *%s* is overdue on attention.",
	"😤 %s, this is getting old. *%s* — just do it already.",
	"📉 %s, every hour you ignore *%s* the harder it feels. Start now.",
}

// aggressive — getting frustrated
var aggressive = []string{
	"🔥 %s, what is going on?! *%s* is STILL pending.",
	"😠 %s, you are actively avoiding *%s* and we both know it.",
	"💢 %s, I'm not going to pretend this is fine. Do *%s*. Now.",
	"🤦 %s, this is painful to watch. *%s* is not that hard.",
	"😡 %s, stop making excuses and finish *%s*.",
	"⛔ %s, you are sabotaging yourself by ignoring *%s*.",
	"🚨 %s, you're about to let *%s* go overdue. Is that really what you want?",
}

// savage — last warning, no mercy
var savage = []string{
	"💀 %s, this is embarrassing. *%s* has been ignored for way too long.",
	"🪦 %s, your discipline is on life support. Do *%s* or admit you won't.",
	"😤 %s, future you is going to be furious at present you because of *%s*.",
	"🧨 %s, this is your LAST chance before *%s* goes overdue. Last. Chance.",
	"🫠 %s, you have completely given up on *%s*. Prove me wrong. Right now.",
	"😮‍💨 %s, I've reminded you over and over. *%s* is still there. Do something.",
	"🔴 %s, one more ignored reminder and *%s* goes overdue. Is that what you want?",
}

// RandomScolding returns a random nag message at the given severity level.
// level 0 = gentle, 1 = pressure, 2 = aggressive, 3+ = savage.
func RandomScolding(level int, name, task string) string {
	var pool []string
	switch level {
	case 0:
		pool = gentle
	case 1:
		pool = pressure
	case 2:
		pool = aggressive
	default:
		pool = savage
	}
	return fmt.Sprintf(pool[rand.Intn(len(pool))], name, task)
}

// NagLevel maps the current nag count to a severity level (0–3).
func NagLevel(nagCount, maxNagCount int) int {
	if maxNagCount == 0 {
		return 0
	}
	ratio := float64(nagCount) / float64(maxNagCount)
	switch {
	case ratio < 0.25:
		return 0
	case ratio < 0.50:
		return 1
	case ratio < 0.75:
		return 2
	default:
		return 3
	}
}

// TaskOverdue returns the message sent when a task has exceeded the max nag count.
var taskOverduePool = []string{
	"☠️ *%s, that's it.*\n\nYou ignored *%s* one too many times. It's now *Overdue*. No more reminders — but it's still on your list.",
	"🪦 *Game over for now, %s.*\n\n*%s* has been marked *Overdue*. You had your chances. It's still there waiting.",
	"😤 *%s, I'm done nagging you about this.*\n\n*%s* is now *Overdue*. You can still do it — or keep ignoring it. Your call.",
	"🔕 *Alright %s, message received.*\n\nYou clearly don't want to do *%s* right now. Marked as *Overdue*. Ball's in your court.",
	"📛 *%s, task failure incoming.*\n\n*%s* is *Overdue*. This is what happens when reminders get ignored. Fix it when you're ready.",
}

func TaskOverdue(name, title string) string {
	tpl := taskOverduePool[rand.Intn(len(taskOverduePool))]
	return fmt.Sprintf(tpl, name, title)
}
