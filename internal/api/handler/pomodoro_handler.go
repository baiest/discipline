package handler

import (
	"encoding/json"
	"net/http"

	"github.com/baiest/discipline/internal/api/middleware"
	"github.com/baiest/discipline/internal/services"
)

// PomodoroHandler exposes HTTP endpoints for pomodoro sessions.
type PomodoroHandler struct {
	pomodoroService services.PomodoroService
}

// NewPomodoroHandler creates a new PomodoroHandler.
func NewPomodoroHandler(pomodoroService services.PomodoroService) *PomodoroHandler {
	return &PomodoroHandler{pomodoroService: pomodoroService}
}

// Start handles POST /pomodoro/start.
func (h *PomodoroHandler) Start(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	var body struct {
		Minutes int `json:"minutes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}
	if body.Minutes <= 0 {
		body.Minutes = 25
	}

	// For API, chatID is 0 (no Telegram chat).
	session, err := h.pomodoroService.StartSession(r.Context(), claims.UserID, 0, body.Minutes)
	if err != nil {
		writeError(w, http.StatusConflict, "session_active", "A pomodoro session is already active")
		return
	}

	writeData(w, http.StatusCreated, session)
}

// Complete handles POST /pomodoro/complete.
func (h *PomodoroHandler) Complete(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	session, err := h.pomodoroService.FindActiveSession(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to find session")
		return
	}
	if session == nil {
		writeError(w, http.StatusNotFound, "no_session", "No active pomodoro session")
		return
	}

	updated, err := h.pomodoroService.CompleteFocus(r.Context(), session.ID, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to complete focus block")
		return
	}

	writeData(w, http.StatusOK, updated)
}

// Active handles GET /pomodoro/active.
func (h *PomodoroHandler) Active(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	session, err := h.pomodoroService.FindActiveSession(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to find session")
		return
	}
	if session == nil {
		writeData(w, http.StatusOK, nil)
		return
	}

	writeData(w, http.StatusOK, session)
}
