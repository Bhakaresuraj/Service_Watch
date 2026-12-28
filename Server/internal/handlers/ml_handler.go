package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/middleware"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/mlclient"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/services"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

type MLHandler struct {
	ml *services.MLService
}

func NewMLHandler(ml *services.MLService) *MLHandler {
	return &MLHandler{ml: ml}
}

// GET /api/ml/health
func (h *MLHandler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.ml.Health(r.Context()); err != nil {
		utils.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "unavailable",
			"error":  "ML service is not reachable",
		})
		return
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GET /api/services/{id}/ml-insights?limit=100
func (h *MLHandler) Insights(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if value, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && value >= 15 && value <= 500 {
		limit = value
	}

	insights, err := h.ml.GetInsights(r.Context(), middleware.UserID(r), r.PathValue("id"), limit)
	if err != nil {
		if errors.Is(err, mlclient.ErrUnavailable) {
			utils.WriteError(w, http.StatusServiceUnavailable, "ML service is offline (start ml-service on port 8000)")
			return
		}
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, insights)
}

// GET /api/services/{id}/ml-history
func (h *MLHandler) History(w http.ResponseWriter, r *http.Request) {
	list, err := h.ml.GetHistory(r.Context(), middleware.UserID(r), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	utils.WriteJSON(w, http.StatusOK, list)
}