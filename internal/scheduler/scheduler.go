package scheduler

import (
	"context"
	"fmt"
	"log"

	"github.com/robfig/cron/v3"
)

// Job is a function that runs on a cron schedule.
type Job func(ctx context.Context)

// Scheduler wraps robfig/cron and provides a named-job registration API.
type Scheduler struct {
	cron *cron.Cron
	ctx  context.Context // set at Start time; nil until then
}

// New creates a Scheduler. Pass cron.WithLocation to set a non-UTC timezone.
// The context (used to cancel running jobs) is provided at Start time so that
// the app's cancellable context — only available when Run is called — can be
// threaded through correctly (M3 fix).
func New(opts ...cron.Option) *Scheduler {
	return &Scheduler{cron: cron.New(opts...)}
}

// Register adds a named job on the given standard 5-field cron expression.
//
//	scheduler.Register("medication_reminder", "0 8 * * *", job)
func (s *Scheduler) Register(name, expr string, job Job) error {
	_, err := s.cron.AddFunc(expr, func() {
		log.Printf("scheduler: running %q", name)
		job(s.ctx)
	})
	if err != nil {
		return fmt.Errorf("register job %q (%s): %w", name, expr, err)
	}
	log.Printf("scheduler: registered %q with expression %q", name, expr)
	return nil
}

// Start begins the scheduler using ctx for all job executions. Non-blocking.
// M3 fix: jobs now receive the app's cancellable context, so they respect
// graceful shutdown instead of running against context.Background().
func (s *Scheduler) Start(ctx context.Context) {
	s.ctx = ctx
	s.cron.Start()
	log.Println("scheduler: started")
}

// Stop gracefully drains running jobs and stops the scheduler.
func (s *Scheduler) Stop() {
	<-s.cron.Stop().Done()
	log.Println("scheduler: stopped")
}
