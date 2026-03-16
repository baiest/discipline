package handler

import (
	"net/http"
	"time"

	"github.com/baiest/discipline/internal/api/middleware"
	"github.com/baiest/discipline/internal/services"
)

// WaterHandler exposes HTTP endpoints for water intake tracking.
type WaterHandler struct {
	hydrationService services.HydrationService
}

// NewWaterHandler creates a new WaterHandler.
func NewWaterHandler(hydrationService services.HydrationService) *WaterHandler {
	return &WaterHandler{hydrationService: hydrationService}
}

// Drink handles POST /water/drink.
func (h *WaterHandler) Drink(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	today := time.Now().UTC().Format("2006-01-02")
	current, goal, goalReached, err := h.hydrationService.DrinkGlass(r.Context(), claims.UserID, today)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to log water intake")
		return
	}

	writeData(w, http.StatusOK, map[string]any{
		"current":      current,
		"goal":         goal,
		"goal_reached": goalReached,
	})
}

// Today handles GET /water/today.
func (h *WaterHandler) Today(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	habit, err := h.hydrationService.GetHabit(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load hydration data")
		return
	}
	if habit == nil {
		writeData(w, http.StatusOK, map[string]any{
			"current": 0,
			"goal":    0,
			"configured": false,
		})
		return
	}

	writeData(w, http.StatusOK, map[string]any{
		"current":    habit.CurrentCount,
		"goal":       habit.DailyGoal,
		"configured": true,
	})
}
