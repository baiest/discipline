package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/baiest/discipline/internal/auth/service"
)

// PlanHandler exposes HTTP endpoints for plan and subscription management.
type PlanHandler struct {
	planService service.PlanService
}

// NewPlanHandler creates a new PlanHandler.
func NewPlanHandler(planService service.PlanService) *PlanHandler {
	return &PlanHandler{planService: planService}
}

// ListPlans handles GET /plans.
func (h *PlanHandler) ListPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.planService.ListPlans(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load plans")
		return
	}
	writeData(w, http.StatusOK, plans)
}

// GetPlan handles GET /plans/{slug}.
func (h *PlanHandler) GetPlan(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		writeError(w, http.StatusBadRequest, "missing_slug", "Plan slug is required")
		return
	}

	plans, err := h.planService.ListPlans(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load plans")
		return
	}

	for _, p := range plans {
		if p.Slug == slug {
			writeData(w, http.StatusOK, p)
			return
		}
	}

	writeError(w, http.StatusNotFound, "not_found", "Plan not found")
}

// Subscribe handles POST /subscribe.
func (h *PlanHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	var body struct {
		PlanID int64 `json:"plan_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "Invalid request body")
		return
	}

	sub, err := h.planService.Subscribe(r.Context(), claims.UserID, body.PlanID)
	if err != nil {
		if errors.Is(err, service.ErrAlreadySubscribed) {
			writeError(w, http.StatusConflict, "already_subscribed", "Cancel current subscription first")
			return
		}
		if errors.Is(err, service.ErrPlanNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "Plan not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "Subscription failed")
		return
	}

	writeData(w, http.StatusCreated, sub)
}

// Cancel handles POST /subscribe/cancel.
func (h *PlanHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	if err := h.planService.CancelSubscription(r.Context(), claims.UserID); err != nil {
		if errors.Is(err, service.ErrNoActiveSubscription) {
			writeError(w, http.StatusNotFound, "not_found", "No active subscription")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "Cancellation failed")
		return
	}

	writeData(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

// GetSubscription handles GET /subscription.
func (h *PlanHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	sub, err := h.planService.GetActiveSubscription(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "Failed to load subscription")
		return
	}
	if sub == nil {
		writeError(w, http.StatusNotFound, "not_found", "No active subscription")
		return
	}

	writeData(w, http.StatusOK, sub)
}
