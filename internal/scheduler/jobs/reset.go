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
		overdue, err := taskRepo.FindOverdue(ctx, now)
		if err != nil {
			log.Printf("reset job: find overdue tasks: %v", err)
			return
		}

		overdueUserIDs := map[int64]bool{}
		for _, t := range overdue {
			t.Status = domain.TaskStatusOverdue
			if err := taskRepo.Update(ctx, t); err != nil {
				log.Printf("reset job: mark task %d overdue: %v", t.ID, err)
				continue
			}

			overdueUserIDs[t.UserID] = true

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

		// Reset streak for every user whose tasks went overdue.
		for userID := range overdueUserIDs {
			if err := userRepo.ResetStreak(ctx, userID); err != nil {
				log.Printf("reset job: reset streak user %d: %v", userID, err)
			}
		}

		// Increment streak for users who completed at least one task in the
		// last 24 hours and had no overdue tasks.
		since := now.Add(-24 * time.Hour)
		completedUsers, err := progRepo.FindUsersWithTaskCompletionSince(ctx, since)
		if err != nil {
			log.Printf("reset job: find completions: %v", err)
			return
		}
		for _, userID := range completedUsers {
			if !overdueUserIDs[userID] {
				if err := userRepo.IncrementStreak(ctx, userID); err != nil {
					log.Printf("reset job: increment streak user %d: %v", userID, err)
				}
			}
		}

		if len(overdue) > 0 {
			log.Printf("reset job: marked %d task(s) overdue", len(overdue))

			// Notify all affected users about the daily reset.
			for userID := range overdueUserIDs {
				if notif != nil {
					_ = notif.Notify(ctx, userID, domain.EventDailyReset, map[string]any{
						"overdue_count": len(overdue),
					})
				}
			}
		}

		// Revive all overdue tasks (including those just penalised above) so
		// users get a fresh chance each day. reminded_at and nag_count are
		// cleared so the reminder/nag cycle can fire again from scratch.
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
