package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/volchkovski/empl-dept-api/internal/models"
	"github.com/volchkovski/empl-dept-api/internal/service"
	handlermock "github.com/volchkovski/empl-dept-api/internal/transport/http/handler/mock"
)

func TestEmployeeHandler_Create_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockEmployeeService(ctrl)

	svc.EXPECT().
		Create(gomock.Any(), uint(1), "Alice", "Dev", gomock.Nil()).
		Return(&models.Employee{ID: 1, DepartmentID: 1, FullName: "Alice", Position: "Dev"}, nil)

	h := NewEmployeeHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", strings.NewReader(`{"full_name":"Alice","position":"Dev"}`))
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)

	var e models.Employee
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.Equal(t, "Alice", e.FullName)
	assert.Equal(t, uint(1), e.DepartmentID)
}

func TestEmployeeHandler_Create_DepartmentNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockEmployeeService(ctrl)

	svc.EXPECT().
		Create(gomock.Any(), uint(99), "Bob", "QA", gomock.Nil()).
		Return(nil, service.ErrDepNotFound)

	h := NewEmployeeHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/departments/99/employees/", strings.NewReader(`{"full_name":"Bob","position":"QA"}`))
	req.SetPathValue("id", "99")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestEmployeeHandler_Create_InvalidDepartmentID(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	svc := handlermock.NewMockEmployeeService(ctrl)

	h := NewEmployeeHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/departments/0/employees/", strings.NewReader(`{}`))
	req.SetPathValue("id", "0")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}
