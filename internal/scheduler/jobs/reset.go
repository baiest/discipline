package jobs

import (
	"context"
	"log"
	"time"

	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/repository"
	"github.com/baiest/discipline/internal/services"
)

// DailyResetJob returns a job that marks overdue tasks and applies point
// penalties. Designed for the "0 0 * * *" (midnight) schedule.
func DailyResetJob(
	taskRepo repository.TaskRepository,
	userRepo repository.UserRepository,
	points services.PointsService,
) func(ctx context.Context) {
	return func(ctx context.Context) {
		overdue, err := taskRepo.FindOverdue(ctx, time.Now().UTC())
		if err != nil {
			log.Printf("reset job: find overdue tasks: %v", err)
			return
		}

		for _, t := range overdue {
			t.Status = domain.TaskStatusOverdue
			if err := taskRepo.Update(ctx, t); err != nil {
				log.Printf("reset job: mark task %d overdue: %v", t.ID, err)
				continue
			}

			// Deduct half the task's value as a penalty.
			penalty := t.Points / 2
			if penalty < 1 {
				penalty = 1
			}
			if err := points.DeductPoints(ctx, t.UserID, penalty, "Overdue penalty: "+t.Title); err != nil {
				log.Printf("reset job: deduct points user %d: %v", t.UserID, err)
			}
		}

		if len(overdue) > 0 {
			log.Printf("reset job: marked %d task(s) overdue", len(overdue))
		}
	}
}
