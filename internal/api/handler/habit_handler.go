package handler

import (
	"encoding/json"
	"net/http"

	"github.com/baiest/discipline/internal/api/middleware"
	"github.com/baiest/discipline/internal/services"
)

// HabitHandler exposes HTTP endpoints for habit management.
type HabitHandler struct {
	hydrationService services.HydrationService
	exerciseService  services.ExerciseService
}

// NewHabitHandler creates a new HabitHandler.
func NewHabitHandler(hydration services.HydrationService, exercise services.ExerciseService) *HabitHandler {
	return &HabitHandler{
		hydrationService: hydration,
		exerciseService:  exercise,
	}
}

// List handles GET /habits.
func (h *HabitHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	water, err := h.hydrationService.GetHabit(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load habits")
		return
	}

	exercise, err := h.exerciseService.ListSessions(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load habits")
		return
	}

	writeData(w, http.StatusOK, map[string]any{
		"water":    water,
		"exercise": exercise,
	})
}

// SetWaterGoal handles POST /habits/water.
func (h *HabitHandler) SetWaterGoal(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	var body struct {
		GlassesPerDay int `json:"glasses_per_day"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	if body.GlassesPerDay <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_goal", "Glasses per day must be positive")
		return
	}

	if err := h.hydrationService.SetGoal(r.Context(), claims.UserID, body.GlassesPerDay); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to set water goal")
		return
	}

	writeData(w, http.StatusOK, map[string]any{
		"glasses_per_day": body.GlassesPerDay,
	})
}

// SetExercise handles POST /habits/exercise.
func (h *HabitHandler) SetExercise(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	var body struct {
		Name            string `json:"name"`     // session name, defaults to "default"
		Time            string `json:"time"`     // HH:MM
		DurationMinutes int    `json:"duration"` // minutes
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	if body.Time == "" || body.DurationMinutes <= 0 {
		writeError(w, http.StatusBadRequest, "missing_fields", "Time and duration are required")
		return
	}
	if body.Name == "" {
		body.Name = "default"
	}

	if err := h.exerciseService.AddSession(r.Context(), claims.UserID, body.Name, body.Time, body.DurationMinutes); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to set exercise schedule")
		return
	}

	writeData(w, http.StatusOK, map[string]any{
		"name":     body.Name,
		"time":     body.Time,
		"duration": body.DurationMinutes,
	})
}
