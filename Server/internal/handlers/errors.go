package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/services"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

// writeServiceError converts an error from the service layer into the
// right HTTP status code. Unknown errors are logged and shown as a
// generic 500 so internal details never leak to the user.
func writeServiceError(w http.ResponseWriter, err error) {
	var validationErr *services.ValidationError

	switch {
	case errors.As(err, &validationErr):
		utils.WriteError(w, http.StatusBadRequest, validationErr.Message)
	case errors.Is(err, services.ErrInvalidCredentials):
		utils.WriteError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, services.ErrEmailTaken):
		utils.WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, services.ErrServiceLimit):
		utils.WriteError(w, http.StatusForbidden, "you have reached the limit of 50 services")
	case errors.Is(err, repositories.ErrServiceNotFound):
		utils.WriteError(w, http.StatusNotFound, "service not found")
	case errors.Is(err, repositories.ErrUserNotFound):
		utils.WriteError(w, http.StatusNotFound, "user not found")
	default:
		log.Printf("internal error: %v", err)
		utils.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
