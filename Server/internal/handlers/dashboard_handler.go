package handlers

import (
	"net/http"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/middleware"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/services"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

type DashboardHandler struct {
	dashboard *services.DashboardService
}

func NewDashboardHandler(dashboard *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboard: dashboard}
}

// GET /api/dashboard
func (h *DashboardHandler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.dashboard.GetStats(r.Context(), middleware.UserID(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, stats)
}

// GET /api/incidents?status=OPEN
func (h *DashboardHandler) Incidents(w http.ResponseWriter, r *http.Request) {
	list, err := h.dashboard.ListIncidents(r.Context(), middleware.UserID(r), r.URL.Query().Get("status"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, list)
}

// GET /api/notifications
func (h *DashboardHandler) Notifications(w http.ResponseWriter, r *http.Request) {
	list, err := h.dashboard.ListNotifications(r.Context(), middleware.UserID(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, list)
}
