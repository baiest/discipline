package scheduler

import (
	"context"
	"fmt"
	"log"

	"github.com/robfig/cron/v3"
)

// Job is a function that runs on a cron schedule.
type Job func(ctx context.Context)

// JobInfo holds the metadata stored for each registered job.
type JobInfo struct {
	Name string
	Expr string
}

// Scheduler wraps robfig/cron and provides a named-job registration API.
type Scheduler struct {
	cron    *cron.Cron
	ctx     context.Context // set at Start time; nil until then
	jobs    []JobInfo
	maxJobs int
}

// New creates a Scheduler. Pass cron.WithLocation to set a non-UTC timezone.
// The context (used to cancel running jobs) is provided at Start time so that
// the app's cancellable context — only available when Run is called — can be
// threaded through correctly (M3 fix).
func New(maxJobs int, opts ...cron.Option) *Scheduler {
	return &Scheduler{cron: cron.New(opts...), maxJobs: maxJobs}
}

// Register adds a named job on the given standard 5-field cron expression.
//
//	scheduler.Register("medication_reminder", "0 8 * * *", job)
func (s *Scheduler) Register(name, expr string, job Job) error {
	if s.maxJobs > 0 && len(s.jobs) >= s.maxJobs {
		return fmt.Errorf("scheduler job limit reached (%d/%d) — increase MAX_SCHEDULER_JOBS to add more", len(s.jobs), s.maxJobs)
	}
	_, err := s.cron.AddFunc(expr, func() {
		log.Printf("scheduler: running %q", name)
		job(s.ctx)
	})
	if err != nil {
		return fmt.Errorf("register job %q (%s): %w", name, expr, err)
	}
	s.jobs = append(s.jobs, JobInfo{Name: name, Expr: expr})
	log.Printf("scheduler: registered %q with expression %q", name, expr)
	return nil
}

// Jobs returns a snapshot of all registered jobs and their cron expressions.
func (s *Scheduler) Jobs() []JobInfo {
	out := make([]JobInfo, len(s.jobs))
	copy(out, s.jobs)
	return out
}

// Len returns the number of registered jobs.
func (s *Scheduler) Len() int { return len(s.jobs) }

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
