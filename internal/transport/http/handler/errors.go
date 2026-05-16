package handler

import (
	"errors"
	"net/http"

	"github.com/volchkovski/empl-dept-api/internal/service"
)

func writeServiceError(w http.ResponseWriter, err error) {
	var ve *service.ValidationError
	if errors.As(err, &ve) {
		writeError(w, http.StatusBadRequest, ve.Message)
		return
	}

	switch {
	case errors.Is(err, service.ErrDepNotFound):
		writeError(w, http.StatusNotFound, "department not found")
	case errors.Is(err, service.ErrDepNameExistsInParent):
		writeError(w, http.StatusConflict, "department name already exists under this parent")
	case errors.Is(err, service.ErrCycle):
		writeError(w, http.StatusConflict, "cannot move department into its own subtree")
	case errors.Is(err, service.ErrSelfParent):
		writeError(w, http.StatusConflict, "department cannot be its own parent")
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
