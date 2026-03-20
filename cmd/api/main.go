package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/baiest/discipline/internal/api"
	reposqlite "github.com/baiest/discipline/internal/repository/sqlite"
	"github.com/baiest/discipline/internal/services"
)

func main() {
	godotenv.Load()

	cfg := api.Config{
		Port:           envOrDefault("API_PORT", "8080"),
		DatabaseURL:    envOrDefault("DATABASE_URL", "discipline.db"),
		AuthServiceURL: envOrDefault("AUTH_SERVICE_URL", "http://localhost:8081"),
		Timezone:       envOrDefault("TIMEZONE", "UTC"),
	}

	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Fatalf("[api] invalid timezone %q: %v", cfg.Timezone, err)
	}

	// Open the same DB the bot uses.
	db, err := reposqlite.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("[api] failed to open db: %v", err)
	}
	defer db.Close()

	// Build repositories (reusing existing sqlite implementations).
	userRepo := reposqlite.NewUserRepository(db)
	taskRepo := reposqlite.NewTaskRepository(db, loc)
	progressRepo := reposqlite.NewProgressRepository(db)
	hydrationRepo := reposqlite.NewHydrationRepository(db)
	exerciseRepo := reposqlite.NewExerciseSessionRepository(db)
	pomodoroRepo := reposqlite.NewPomodoroRepository(db)
	notifRepo := reposqlite.NewNotificationRepository(db)

	// Build services (reusing existing service implementations).
	userSvc := services.NewUserService(userRepo)
	pointsSvc := services.NewPointsService(userRepo, progressRepo)
	taskSvc := services.NewTaskService(taskRepo, progressRepo, userRepo, 2, loc) // default 2 minutes
	reportSvc := services.NewReportService(userRepo, taskRepo, progressRepo)
	hydrationSvc := services.NewHydrationService(hydrationRepo)
	exerciseSvc := services.NewExerciseService(exerciseRepo)
	pomodoroSvc := services.NewPomodoroService(pomodoroRepo, pointsSvc)

	svc := api.Services{
		User:      userSvc,
		Task:      taskSvc,
		Points:    pointsSvc,
		Report:    reportSvc,
		Hydration: hydrationSvc,
		Exercise:  exerciseSvc,
		Pomodoro:  pomodoroSvc,
	}

	repos := api.Repos{
		Users:         userRepo,
		Notifications: notifRepo,
	}

	srv, err := api.NewServer(cfg, db, svc, repos)
	if err != nil {
		log.Fatalf("[api] failed to start: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil {
		log.Fatalf("[api] server error: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
