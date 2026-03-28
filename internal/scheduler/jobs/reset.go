package jobs

import (
	"context"
	"log"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/notifier"
	"github.com/baiest/discipline/internal/repository"
	"github.com/baiest/discipline/internal/services"
)

// DailyResetJob returns a job that marks overdue tasks, applies point
// penalties, and updates streaks. Designed for the "0 0 * * *" (midnight) schedule.
func DailyResetJob(
	taskRepo repository.TaskRepository,
	userRepo repository.UserRepository,
	progRepo repository.ProgressRepository,
	points services.PointsService,
	notif notifier.Notifier,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		now := time.Now().UTC()

		// Collect tasks already marked overdue by the nag job before midnight.
		// Without this, users who ignored tasks (and got nagged to overdue) would
		// never have their streak reset because FindOverdue only finds 'pending' tasks.
		preExistingOverdue, err := taskRepo.FindExistingOverdue(ctx)
		if err != nil {
			log.Printf("reset job: find existing overdue: %v", err)
			return
		}

		// Find pending tasks that have now passed their due time.
		newlyOverdue, err := taskRepo.FindOverdue(ctx, now)
		if err != nil {
			log.Printf("reset job: find overdue tasks: %v", err)
			return
		}

		// Build per-user overdue counts from both sets.
		overdueCountPerUser := map[int64]int{}
		for _, t := range preExistingOverdue {
			overdueCountPerUser[t.UserID]++
		}
		for _, t := range newlyOverdue {
			t.Status = domain.TaskStatusOverdue
			if err := taskRepo.Update(ctx, t); err != nil {
				log.Printf("reset job: mark task %d overdue: %v", t.ID, err)
				continue
			}

			overdueCountPerUser[t.UserID]++

			// Deduct half the task's value as a penalty.
			penalty := t.Points / 2
			if penalty < 1 {
				penalty = 1
			}
			if err := points.DeductPoints(ctx, t.UserID, penalty, "Overdue penalty: "+t.Title); err != nil {
				log.Printf("reset job: deduct points user %d: %v", t.UserID, err)
			}

			if notif != nil {
				_ = notif.Notify(ctx, t.UserID, domain.EventPointsUpdate, map[string]any{
					"task_id": t.ID,
					"title":   t.Title,
					"penalty": penalty,
				})
			}
		}

		// Reset streak for every user with any overdue tasks (pre-existing or new).
		for userID := range overdueCountPerUser {
			if err := userRepo.ResetStreak(ctx, userID); err != nil {
				log.Printf("reset job: reset streak user %d: %v", userID, err)
			}
		}

		// Increment streak only for users who completed at least half of their
		// due tasks in the last 24 hours and had no overdue tasks.
		// Condition: completed * 2 >= (completed + overdue) i.e. completed >= total/2.
		since := now.Add(-24 * time.Hour)
		completionCounts, err := progRepo.CountTaskCompletionsByUserSince(ctx, since)
		if err != nil {
			log.Printf("reset job: count completions: %v", err)
			return
		}
		for userID := range completionCounts {
			if overdueCountPerUser[userID] > 0 {
				continue // streak already reset above; half-threshold handled below
			}
			// No overdue tasks: increment unconditionally (all due tasks were done).
			if err := userRepo.IncrementStreak(ctx, userID); err != nil {
				log.Printf("reset job: increment streak user %d: %v", userID, err)
			}
		}
		// For users who have both completions AND overdue tasks, check the half threshold.
		for userID, overdueCount := range overdueCountPerUser {
			completed := completionCounts[userID]
			total := completed + overdueCount
			if total > 0 && completed*2 >= total {
				// Completed at least half — reward the partial effort.
				if err := userRepo.IncrementStreak(ctx, userID); err != nil {
					log.Printf("reset job: increment streak user %d: %v", userID, err)
				}
			}
		}

		if len(newlyOverdue) > 0 {
			log.Printf("reset job: marked %d task(s) overdue", len(newlyOverdue))

			for userID := range overdueCountPerUser {
				if notif != nil {
					_ = notif.Notify(ctx, userID, domain.EventDailyReset, map[string]any{
						"overdue_count": overdueCountPerUser[userID],
					})
				}
			}
		}

		// Revive all overdue tasks so users get a fresh chance each day.
		revived, err := taskRepo.ReviveOverdue(ctx)
		if err != nil {
			log.Printf("reset job: revive overdue tasks: %v", err)
			return
		}
		if revived > 0 {
			log.Printf("reset job: revived %d overdue task(s) to pending", revived)
		}
	}
}
