package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/volchkovski/empl-dept-api/internal/models"
	repomock "github.com/volchkovski/empl-dept-api/internal/repository/mock"
)

func TestEmployeeService_Create_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	empRepo := repomock.NewMockEmployeeRepository(ctrl)

	deptRepo.EXPECT().Exists(gomock.Any(), uint(1)).Return(true, nil)
	empRepo.EXPECT().
		CreateEmployee(gomock.Any(), gomock.AssignableToTypeOf(&models.Employee{})).
		DoAndReturn(func(_ context.Context, e *models.Employee) (*models.Employee, error) {
			assert.Equal(t, "Alice", e.FullName)
			assert.Equal(t, "Developer", e.Position)
			assert.Equal(t, uint(1), e.DepartmentID)
			e.ID = 5
			return e, nil
		})

	svc := NewEmployeeService(deptRepo, empRepo)
	e, err := svc.Create(context.Background(), 1, "  Alice  ", " Developer ", nil)

	require.NoError(t, err)
	assert.Equal(t, uint(5), e.ID)
	assert.Equal(t, "Alice", e.FullName)
}

func TestEmployeeService_Create_DepartmentNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	empRepo := repomock.NewMockEmployeeRepository(ctrl)

	deptRepo.EXPECT().Exists(gomock.Any(), uint(99)).Return(false, nil)

	svc := NewEmployeeService(deptRepo, empRepo)
	_, err := svc.Create(context.Background(), 99, "Bob", "QA", nil)

	require.ErrorIs(t, err, ErrDepNotFound)
}

func TestEmployeeService_Create_Validation(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	deptRepo := repomock.NewMockDepartmentRepository(ctrl)
	empRepo := repomock.NewMockEmployeeRepository(ctrl)

	svc := NewEmployeeService(deptRepo, empRepo)

	_, err := svc.Create(context.Background(), 1, "", "Dev", nil)
	require.Error(t, err)

	_, err = svc.Create(context.Background(), 1, "Bob", "", nil)
	require.Error(t, err)
}
