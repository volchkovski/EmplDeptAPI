package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/volchkovski/empl-dept-api/internal/models"
	"github.com/volchkovski/empl-dept-api/internal/service"
	handlermock "github.com/volchkovski/empl-dept-api/internal/transport/http/handler/mock"
)

func TestDepartmentHandler_Create_ValidationError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockDepartmentService(ctrl)

	svc.EXPECT().
		Create(gomock.Any(), "   ", gomock.Nil()).
		Return(nil, &service.ValidationError{Message: "name must be between 1 and 200 characters"})

	h := NewDepartmentHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/departments/", strings.NewReader(`{"name":"   "}`))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	assertJSONError(t, rec, "name must be between 1 and 200 characters")
}

func TestDepartmentHandler_Create_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockDepartmentService(ctrl)

	svc.EXPECT().
		Create(gomock.Any(), "Engineering", gomock.Nil()).
		Return(&models.Department{ID: 1, Name: "Engineering"}, nil)

	h := NewDepartmentHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/departments/", strings.NewReader(`{"name":"Engineering"}`))
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)

	var d models.Department
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&d))
	assert.Equal(t, uint(1), d.ID)
	assert.Equal(t, "Engineering", d.Name)
}

func TestDepartmentHandler_GetByID_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockDepartmentService(ctrl)

	now := time.Now()
	svc.EXPECT().
		GetByID(gomock.Any(), uint(1), 1, true).
		Return(&models.Department{
			ID:        1,
			Name:      "Root",
			CreatedAt: now,
			Employees: []models.Employee{{ID: 2, FullName: "Alice"}},
		}, nil)

	h := NewDepartmentHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/departments/1?depth=1", nil)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var resp departmentDetailResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Equal(t, "Root", resp.Department.Name)
	require.Len(t, resp.Employees, 1)
	assert.Equal(t, "Alice", resp.Employees[0].FullName)
}

func TestDepartmentHandler_GetByID_InvalidDepth(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockDepartmentService(ctrl)

	h := NewDepartmentHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/departments/1?depth=10", nil)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestDepartmentHandler_GetByID_NotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockDepartmentService(ctrl)

	svc.EXPECT().
		GetByID(gomock.Any(), uint(1), 1, true).
		Return(nil, service.ErrDepNotFound)

	h := NewDepartmentHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/departments/1", nil)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	h.GetByID(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestDepartmentHandler_Update_CycleConflict(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockDepartmentService(ctrl)

	svc.EXPECT().
		Update(gomock.Any(), uint(1), gomock.Nil(), gomock.Any()).
		Return(nil, service.ErrCycle)

	h := NewDepartmentHandler(svc)
	req := httptest.NewRequest(http.MethodPatch, "/departments/1", strings.NewReader(`{"parent_id":2}`))
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	h.Update(rec, req)

	require.Equal(t, http.StatusConflict, rec.Code)
}

func TestDepartmentHandler_Delete_NoContent(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockDepartmentService(ctrl)

	svc.EXPECT().
		Delete(gomock.Any(), uint(1), uint(0), "cascade").
		Return(nil)

	h := NewDepartmentHandler(svc)
	req := httptest.NewRequest(http.MethodDelete, "/departments/1?mode=cascade", nil)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	h.Delete(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
}

func TestDepartmentHandler_Delete_ReassignMissingTarget(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockDepartmentService(ctrl)

	h := NewDepartmentHandler(svc)
	req := httptest.NewRequest(http.MethodDelete, "/departments/1?mode=reassign", nil)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	h.Delete(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func assertJSONError(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	var body map[string]string
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.Equal(t, want, body["error"])
}
