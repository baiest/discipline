package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/baiest/discipline/internal/api/middleware"
	"github.com/baiest/discipline/internal/domain"
	"github.com/baiest/discipline/internal/services"
)

// TaskHandler exposes HTTP endpoints for task management.
type TaskHandler struct {
	taskService services.TaskService
}

// NewTaskHandler creates a new TaskHandler.
func NewTaskHandler(taskService services.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// taskRequest is the JSON body for POST /tasks.
type taskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Points      int    `json:"points"`
	Recurrence  string `json:"recurrence"`
	DueAt       string `json:"due_at"` // RFC3339
}

// taskResponse is the JSON representation of a task.
type taskResponse struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Points      int     `json:"points"`
	Status      string  `json:"status"`
	Recurrence  string  `json:"recurrence"`
	DueAt       *string `json:"due_at,omitempty"`
	CompletedAt *string `json:"completed_at,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

func toTaskResponse(t *domain.Task) taskResponse {
	resp := taskResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Points:      t.Points,
		Status:      string(t.Status),
		Recurrence:  string(t.Recurrence),
		CreatedAt:   t.CreatedAt.Format(time.RFC3339),
	}
	if t.DueAt != nil {
		s := t.DueAt.Format(time.RFC3339)
		resp.DueAt = &s
	}
	if t.CompletedAt != nil {
		s := t.CompletedAt.Format(time.RFC3339)
		resp.CompletedAt = &s
	}
	return resp
}

// List handles GET /tasks.
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	tasks, err := h.taskService.ListPendingTasks(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load tasks")
		return
	}

	resp := make([]taskResponse, len(tasks))
	for i, t := range tasks {
		resp[i] = toTaskResponse(t)
	}
	writeData(w, http.StatusOK, resp)
}

// Create handles POST /tasks.
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}

	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "missing_fields", "Title is required")
		return
	}
	if req.Points <= 0 {
		req.Points = 1
	}

	input := services.CreateTaskInput{
		UserID:      claims.UserID,
		Title:       req.Title,
		Description: req.Description,
		Points:      req.Points,
		Recurrence:  domain.Recurrence(req.Recurrence),
	}

	if req.DueAt != "" {
		t, err := time.Parse(time.RFC3339, req.DueAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_due_at", "due_at must be RFC3339 format")
			return
		}
		input.DueAt = &t
	}

	task, err := h.taskService.CreateTask(r.Context(), input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to create task")
		return
	}

	writeData(w, http.StatusCreated, toTaskResponse(task))
}

// Complete handles POST /tasks/{id}/complete.
func (h *TaskHandler) Complete(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "Invalid task ID")
		return
	}

	task, err := h.taskService.CompleteTask(r.Context(), taskID, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to complete task")
		return
	}

	writeData(w, http.StatusOK, toTaskResponse(task))
}

// Delete handles DELETE /tasks/{id}.
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "Invalid task ID")
		return
	}

	if err := h.taskService.DeleteTask(r.Context(), taskID, claims.UserID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to delete task")
		return
	}

	writeData(w, http.StatusOK, map[string]string{"status": "deleted"})
}
