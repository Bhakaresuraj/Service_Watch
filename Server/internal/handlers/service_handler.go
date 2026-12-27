package handlers

import (
	"net/http"
	"strconv"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/middleware"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/services"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

type ServiceHandler struct {
	manager *services.ServiceManager
}

func NewServiceHandler(manager *services.ServiceManager) *ServiceHandler {
	return &ServiceHandler{manager: manager}
}

// GET /api/services
func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.manager.List(r.Context(), middleware.UserID(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, list)
}

// POST /api/services
func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in services.ServiceInput
	if err := utils.DecodeJSON(w, r, &in); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	svc, err := h.manager.Create(r.Context(), middleware.UserID(r), in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, svc)
}

// GET /api/services/{id}
func (h *ServiceHandler) Get(w http.ResponseWriter, r *http.Request) {
	svc, err := h.manager.Get(r.Context(), middleware.UserID(r), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, svc)
}

// PUT /api/services/{id}
func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in services.ServiceInput
	if err := utils.DecodeJSON(w, r, &in); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	svc, err := h.manager.Update(r.Context(), middleware.UserID(r), r.PathValue("id"), in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, svc)
}

// DELETE /api/services/{id}
func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.manager.Delete(r.Context(), middleware.UserID(r), r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/services/{id}/health-checks?limit=50
func (h *ServiceHandler) HealthChecks(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if value, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && value > 0 && value <= 500 {
		limit = value
	}

	list, err := h.manager.GetHealthChecks(r.Context(), middleware.UserID(r), r.PathValue("id"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, list)
}

// GET /api/services/{id}/incidents
func (h *ServiceHandler) Incidents(w http.ResponseWriter, r *http.Request) {
	list, err := h.manager.GetIncidents(r.Context(), middleware.UserID(r), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, list)
}
