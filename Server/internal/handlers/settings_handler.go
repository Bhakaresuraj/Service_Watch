package handlers

import (
	"net/http"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/middleware"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/services"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

type SettingsHandler struct {
	settings *services.SettingsService
}

func NewSettingsHandler(settings *services.SettingsService) *SettingsHandler {
	return &SettingsHandler{settings: settings}
}

type settingsRequest struct {
	EmailNotificationsEnabled bool `json:"email_notifications_enabled"`
	DownAlertsEnabled         bool `json:"down_alerts_enabled"`
	RecoveryAlertsEnabled     bool `json:"recovery_alerts_enabled"`
}

// GET /api/settings
func (h *SettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	settings, err := h.settings.Get(r.Context(), middleware.UserID(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, settings)
}

// PUT /api/settings
func (h *SettingsHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req settingsRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	settings, err := h.settings.Update(
		r.Context(),
		middleware.UserID(r),
		req.EmailNotificationsEnabled,
		req.DownAlertsEnabled,
		req.RecoveryAlertsEnabled,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, settings)
}
