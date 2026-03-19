package handler

import (
	"net/http"
	"time"

	"github.com/baiest/discipline/internal/api/middleware"
	"github.com/baiest/discipline/internal/services"
)

// StatsHandler exposes HTTP endpoints for daily statistics.
type StatsHandler struct {
	reportService    services.ReportService
	taskService      services.TaskService
	hydrationService services.HydrationService
	userService      services.UserService
	loc              *time.Location
}

// NewStatsHandler creates a new StatsHandler.
func NewStatsHandler(
	reportService services.ReportService,
	taskService services.TaskService,
	hydrationService services.HydrationService,
	userService services.UserService,
	loc *time.Location,
) *StatsHandler {
	if loc == nil {
		loc = time.UTC
	}
	return &StatsHandler{
		reportService:    reportService,
		taskService:      taskService,
		hydrationService: hydrationService,
		userService:      userService,
		loc:              loc,
	}
}

// Today handles GET /stats/today.
func (h *StatsHandler) Today(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	now := time.Now().In(h.loc)
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, h.loc).UTC()

	// Points today.
	pointsToday, err := h.reportService.GetDailyPoints(r.Context(), claims.UserID, startOfDay)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load stats")
		return
	}

	// Pending tasks.
	pending, err := h.taskService.ListPendingTasks(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load tasks")
		return
	}

	// Completed today count.
	allTasks, err := h.taskService.ListAllTasks(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load tasks")
		return
	}
	completedToday := 0
	for _, t := range allTasks {
		if t.CompletedAt != nil && t.CompletedAt.After(startOfDay) {
			completedToday++
		}
	}

	// Water.
	waterCurrent, waterGoal := 0, 0
	habit, err := h.hydrationService.GetHabit(r.Context(), claims.UserID)
	if err == nil && habit != nil {
		waterCurrent = habit.CurrentCount
		waterGoal = habit.DailyGoal
	}

	// User streak.
	streak := 0
	user, err := h.userService.GetByID(r.Context(), claims.UserID)
	if err == nil && user != nil {
		streak = user.Streak
	}

	totalPoints := 0
	if user != nil {
		totalPoints = user.Points
	}

	writeData(w, http.StatusOK, map[string]any{
		"points_today":    pointsToday,
		"total_points":    totalPoints,
		"tasks_completed": completedToday,
		"tasks_pending":   len(pending),
		"water_glasses":   waterCurrent,
		"water_goal":      waterGoal,
		"streak":          streak,
	})
}
