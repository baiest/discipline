package api

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/baiest/discipline/internal/api/client"
	"github.com/baiest/discipline/internal/api/handler"
	apimw "github.com/baiest/discipline/internal/api/middleware"
	"github.com/baiest/discipline/internal/api/ws"
	"github.com/baiest/discipline/internal/docs"
	"github.com/baiest/discipline/internal/repository"
	"github.com/baiest/discipline/internal/services"
)

// Config holds the Task API configuration.
type Config struct {
	Port           string
	DatabaseURL    string
	AuthServiceURL string
	Timezone       string
}

// Repos groups all repositories needed by the Task API.
type Repos struct {
	Users         repository.UserRepository
	Tasks         repository.TaskRepository
	Points        repository.AtomicPointsRepository
	Progress      repository.ProgressRepository
	Hydration     repository.HydrationRepository
	Exercise      repository.ExerciseSessionRepository
	Pomodoro      repository.PomodoroRepository
	Notifications repository.NotificationRepository
}

// Services groups all services needed by the Task API.
type Services struct {
	User      services.UserService
	Task      services.TaskService
	Points    services.PointsService
	Report    services.ReportService
	Hydration services.HydrationService
	Exercise  services.ExerciseService
	Pomodoro  services.PomodoroService
}

// Server is the Task API HTTP server.
type Server struct {
	config Config
	db     *sql.DB
	router chi.Router
	hub    *ws.Hub
	poller *ws.Poller
}

// NewServer creates and wires the Task API.
func NewServer(cfg Config, db *sql.DB, svc Services, repos Repos) (*Server, error) {
	authClient := client.NewHTTPAuthClient(cfg.AuthServiceURL)

	loc := time.UTC
	if cfg.Timezone != "" {
		if l, err := time.LoadLocation(cfg.Timezone); err == nil {
			loc = l
		}
	}

	// Handlers.
	taskHandler := handler.NewTaskHandler(svc.Task)
	habitHandler := handler.NewHabitHandler(svc.Hydration, svc.Exercise)
	pomodoroHandler := handler.NewPomodoroHandler(svc.Pomodoro)
	waterHandler := handler.NewWaterHandler(svc.Hydration)
	statsHandler := handler.NewStatsHandler(svc.Report, svc.Task, svc.Hydration, svc.User, loc)

	// Router.
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))

	// All task API routes require authentication.
	r.Group(func(r chi.Router) {
		r.Use(apimw.JWTAuth(authClient))

		// Tasks.
		r.Get("/tasks", taskHandler.List)
		r.Post("/tasks", taskHandler.Create)
		r.Post("/tasks/{id}/complete", taskHandler.Complete)
		r.Delete("/tasks/{id}", taskHandler.Delete)

		// Habits.
		r.Get("/habits", habitHandler.List)
		r.Post("/habits/water", habitHandler.SetWaterGoal)
		r.Post("/habits/exercise", habitHandler.SetExercise)

		// Pomodoro.
		r.Post("/pomodoro/start", pomodoroHandler.Start)
		r.Post("/pomodoro/complete", pomodoroHandler.Complete)
		r.Get("/pomodoro/active", pomodoroHandler.Active)

		// Water.
		r.Post("/water/drink", waterHandler.Drink)
		r.Get("/water/today", waterHandler.Today)

		// Stats.
		r.Get("/stats/today", statsHandler.Today)
	})

	// ── WebSocket ────────────────────────────────────────────────────────────
	hub := ws.NewHub()
	var poller *ws.Poller
	if repos.Notifications != nil && repos.Users != nil {
		r.Get("/ws", ws.HandleUpgrade(hub, authClient, repos.Users))
		poller = ws.NewPoller(hub, repos.Notifications)
	}

	// Docs & health (public).
	r.Get("/docs", docs.SwaggerHandler("openapi_api.yaml"))
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	return &Server{config: cfg, db: db, router: r, hub: hub, poller: poller}, nil
}

// Run starts the HTTP server. Blocks until ctx is cancelled.
func (s *Server) Run(ctx context.Context) error {
	if s.poller != nil {
		go s.poller.Run(ctx)
		log.Println("[api] WebSocket notification poller started")
	}

	srv := &http.Server{
		Addr:    ":" + s.config.Port,
		Handler: s.router,
	}

	go func() {
		<-ctx.Done()
		log.Println("[api] shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	log.Printf("[api] listening on :%s", s.config.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("api server: %w", err)
	}
	return nil
}
