package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/volchkovski/empl-dept-api/internal/models"
	"github.com/volchkovski/empl-dept-api/internal/repository"
)

type DepartmentService interface {
	Create(ctx context.Context, name string, parentID *uint) (*models.Department, error)
	GetByID(ctx context.Context, depID uint, depth int, withEmpl bool) (*models.Department, error)
	Update(ctx context.Context, depID uint, name *string, parent repository.ParentUpdate) (*models.Department, error)
	Delete(ctx context.Context, depID, reassignToID uint, mode string) error
}

type DepartmentHandler struct {
	svc DepartmentService
}

func NewDepartmentHandler(svc DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{svc: svc}
}

type createDepartmentRequest struct {
	Name     string `json:"name"`
	ParentID *uint  `json:"parent_id"`
}

type updateDepartmentRequest struct {
	Name     *string          `json:"name"`
	ParentID *json.RawMessage `json:"parent_id"`
}

func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createDepartmentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	d, err := h.svc.Create(r.Context(), req.Name, req.ParentID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (h *DepartmentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	depID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}

	depth := 1
	if depthStr := r.URL.Query().Get("depth"); depthStr != "" {
		depth, err = strconv.Atoi(depthStr)
		if err != nil || depth < 1 || depth > 5 {
			writeError(w, http.StatusBadRequest, "depth must be between 1 and 5")
			return
		}
	}

	withEmpl := true
	if withEmplStr := r.URL.Query().Get("include_employees"); withEmplStr != "" {
		withEmpl, err = strconv.ParseBool(withEmplStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "include_employees must be true or false")
			return
		}
	}

	d, err := h.svc.GetByID(r.Context(), depID, depth, withEmpl)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDepartmentDetailResponse(d, withEmpl))
}

func (h *DepartmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	depID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}

	var req updateDepartmentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	parent, err := parseParentUpdate(req.ParentID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	d, err := h.svc.Update(r.Context(), depID, req.Name, parent)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (h *DepartmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	depID, err := parseID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "cascade"
	}

	var reassignTo uint
	if mode == "reassign" {
		reassignStr := r.URL.Query().Get("reassign_to_department_id")
		if reassignStr == "" {
			writeError(w, http.StatusBadRequest, "reassign_to_department_id is required when mode=reassign")
			return
		}
		reassignTo, err = parseID(reassignStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "reassign_to_department_id must be a positive integer")
			return
		}
	}

	if err := h.svc.Delete(r.Context(), depID, reassignTo, mode); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseID(raw string) (uint, error) {
	n, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || n < 1 {
		return 0, errors.New("invalid id")
	}
	return uint(n), nil
}

func parseParentUpdate(raw *json.RawMessage) (repository.ParentUpdate, error) {
	if raw == nil {
		return repository.ParentUpdate{}, nil
	}
	if string(*raw) == "null" {
		return repository.ParentUpdate{Set: true, Value: nil}, nil
	}
	var id uint64
	if err := json.Unmarshal(*raw, &id); err != nil {
		return repository.ParentUpdate{}, errors.New("parent_id must be an integer or null")
	}
	if id < 1 {
		return repository.ParentUpdate{}, errors.New("parent_id must be a positive integer")
	}
	v := uint(id)
	return repository.ParentUpdate{Set: true, Value: &v}, nil
}
