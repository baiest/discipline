package messages

import (
	"fmt"
	"math/rand"
)

func GoodMorning(name string, pendingCount int) string {
	if pendingCount == 0 {
		tpl := loc.Greeting.MorningNoTasks[rand.Intn(len(loc.Greeting.MorningNoTasks))]
		return fmt.Sprintf(tpl, name)
	}
	tpl := loc.Greeting.MorningWithTasks[rand.Intn(len(loc.Greeting.MorningWithTasks))]
	return fmt.Sprintf(tpl, name, pendingCount)
}

func GoodNight(name string, pendingCount, dailyPoints int) string {
	if pendingCount == 0 {
		if dailyPoints == 0 {
			tpl := loc.Greeting.NightNoPendingNoPoints[rand.Intn(len(loc.Greeting.NightNoPendingNoPoints))]
			return fmt.Sprintf(tpl, name)
		}
		tpl := loc.Greeting.NightNoPending[rand.Intn(len(loc.Greeting.NightNoPending))]
		return fmt.Sprintf(tpl, name, dailyPoints)
	}
	tpl := loc.Greeting.NightWithPending[rand.Intn(len(loc.Greeting.NightWithPending))]
	return fmt.Sprintf(tpl, name, dailyPoints, pendingCount)
}
