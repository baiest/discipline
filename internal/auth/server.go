package auth

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/baiest/discipline/internal/auth/handler"
	"github.com/baiest/discipline/internal/auth/infrastructure"
	"github.com/baiest/discipline/internal/auth/repository/sqlite"
	"github.com/baiest/discipline/internal/auth/service"
	"github.com/baiest/discipline/internal/docs"
)

// Config holds the Auth Service configuration.
type Config struct {
	Port          string
	DatabaseURL   string
	JWTSecret     string
	AccessExpiry  time.Duration
	RefreshExpiry time.Duration
	// PublicURL is the externally reachable base URL of this service.
	// Used to build the app-redirect URL sent by the bot. e.g. https://auth.yourdomain.com
	PublicURL string
	// AppScheme is the Flutter deep link scheme. e.g. "discipline"
	AppScheme string
	// BotDatabaseURL is the path to the bot's SQLite database. If set, the auth
	// service will link bot users to auth users during Telegram registration.
	BotDatabaseURL string
}

// Server is the Auth Service HTTP server.
type Server struct {
	config Config
	db     *sql.DB
	router chi.Router
}

// NewServer creates and wires the Auth Service.
func NewServer(cfg Config) (*Server, error) {
	db, err := sqlite.Open(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open auth db: %w", err)
	}

	// Repositories.
	userRepo := sqlite.NewUserRepository(db)
	roleRepo := sqlite.NewRoleRepository(db)
	permRepo := sqlite.NewPermissionRepository(db)
	planRepo := sqlite.NewPlanRepository(db)
	subRepo := sqlite.NewSubscriptionRepository(db)
	quotaRepo := sqlite.NewQuotaRepository(db)

	// Infrastructure.
	jwtMgr := infrastructure.NewJWTManager(cfg.JWTSecret, cfg.AccessExpiry, cfg.RefreshExpiry)
	hasher := infrastructure.NewBcryptHasher()

	// Services.
	var authOpts []service.AuthServiceOption
	if cfg.BotDatabaseURL != "" {
		linker, err := newBotUserLinker(cfg.BotDatabaseURL)
		if err != nil {
			log.Printf("[auth] WARNING: failed to init bot user linker: %v", err)
		} else {
			authOpts = append(authOpts, service.WithBotUserLinker(linker))
			log.Printf("[auth] bot user linker enabled (db=%s)", cfg.BotDatabaseURL)
		}
	}
	authSvc := service.NewAuthService(userRepo, roleRepo, permRepo, planRepo, jwtMgr, hasher, authOpts...)
	planSvc := service.NewPlanService(planRepo, subRepo, quotaRepo, userRepo)
	_ = service.NewPermissionService(userRepo, roleRepo, permRepo)

	// Handlers.
	authHandler := handler.NewAuthHandler(authSvc)
	planHandler := handler.NewPlanHandler(planSvc)
	authMiddleware := handler.NewAuthMiddleware(authSvc)

	// Router.
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))

	// Public routes.
	r.Post("/auth/register", authHandler.Register)
	r.Post("/auth/register-telegram", authHandler.RegisterFromTelegram)
	r.Post("/auth/login", authHandler.Login)
	r.Get("/auth/validate", authHandler.Validate)
	r.Post("/auth/refresh", authHandler.Refresh)
	r.Get("/plans", planHandler.ListPlans)
	r.Get("/plans/{slug}", planHandler.GetPlan)

	// Protected routes.
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.Handler)
		r.Get("/auth/me", authHandler.Me)
		r.Post("/subscribe", planHandler.Subscribe)
		r.Post("/subscribe/cancel", planHandler.Cancel)
		r.Get("/subscription", planHandler.GetSubscription)
	})

	// App redirect: Telegram button links here (HTTPS), page redirects to deep link.
	appScheme := cfg.AppScheme
	r.Get("/auth/app-redirect", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token == "" {
			http.Error(w, "missing token", http.StatusBadRequest)
			return
		}
		deepLink := appScheme + ":///register?token=" + token
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, appRedirectHTML, deepLink, deepLink)
	})

	// Docs & health.
	r.Get("/docs", docs.SwaggerHandler("openapi_auth.yaml"))
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	return &Server{config: cfg, db: db, router: r}, nil
}

// Run starts the HTTP server. Blocks until ctx is cancelled.
func (s *Server) Run(ctx context.Context) error {
	srv := &http.Server{
		Addr:    ":" + s.config.Port,
		Handler: s.router,
	}

	go func() {
		<-ctx.Done()
		log.Println("[auth] shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	log.Printf("[auth] listening on :%s", s.config.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("auth server: %w", err)
	}
	return nil
}

// Close releases database resources.
func (s *Server) Close() error {
	return s.db.Close()
}

// appRedirectHTML is the page served at /auth/app-redirect.
// It immediately redirects the browser to the Flutter deep link.
// %s placeholders: [0] deep link URL, [1] deep link URL (fallback href).
const appRedirectHTML = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Opening Discipline...</title>
  <script>window.location.href = "%s";</script>
</head>
<body style="font-family:sans-serif;text-align:center;padding:40px">
  <p>Opening the app...</p>
  <p>If it doesn't open automatically, <a href="%s">tap here</a>.</p>
</body>
</html>`
