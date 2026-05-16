package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/volchkovski/empl-dept-api/internal/models"
	"github.com/volchkovski/empl-dept-api/internal/repository"
	repomock "github.com/volchkovski/empl-dept-api/internal/repository/mock"
)

func TestDepartmentService_Create_TrimsName(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	repo.EXPECT().
		CreateDepartment(gomock.Any(), gomock.AssignableToTypeOf(&models.Department{})).
		DoAndReturn(func(_ context.Context, d *models.Department) (*models.Department, error) {
			assert.Equal(t, "Backend", d.Name)
			d.ID = 10
			return d, nil
		})

	svc := NewDepartmentService(repo)
	d, err := svc.Create(context.Background(), "  Backend  ", nil)

	require.NoError(t, err)
	assert.Equal(t, "Backend", d.Name)
	assert.Equal(t, uint(10), d.ID)
}

func TestDepartmentService_Create_ParentNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	parentID := uint(99)
	repo.EXPECT().Exists(gomock.Any(), parentID).Return(false, nil)

	svc := NewDepartmentService(repo)
	_, err := svc.Create(context.Background(), "Child", &parentID)

	require.ErrorIs(t, err, ErrDepNotFound)
}

func TestDepartmentService_Create_DuplicateName(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	repo.EXPECT().
		CreateDepartment(gomock.Any(), gomock.Any()).
		Return(nil, repository.ErrDepNameExistsInParent)

	svc := NewDepartmentService(repo)
	_, err := svc.Create(context.Background(), "Backend", nil)

	require.ErrorIs(t, err, ErrDepNameExistsInParent)
}

func TestDepartmentService_GetByID_NotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	repo.EXPECT().
		GetTree(gomock.Any(), uint(1), 1, true).
		Return(nil, repository.ErrDepNotFound)

	svc := NewDepartmentService(repo)
	_, err := svc.GetByID(context.Background(), 1, 1, true)

	require.ErrorIs(t, err, ErrDepNotFound)
}

func TestDepartmentService_Update_Cycle(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	parentID := uint(2)
	repo.EXPECT().Exists(gomock.Any(), uint(1)).Return(true, nil)
	repo.EXPECT().Exists(gomock.Any(), parentID).Return(true, nil)
	repo.EXPECT().IsDescendant(gomock.Any(), uint(1), parentID).Return(true, nil)

	svc := NewDepartmentService(repo)
	_, err := svc.Update(context.Background(), 1, nil, repository.ParentUpdate{Set: true, Value: &parentID})

	require.ErrorIs(t, err, ErrCycle)
}

func TestDepartmentService_Update_SelfParent(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	self := uint(1)
	repo.EXPECT().Exists(gomock.Any(), self).Return(true, nil)

	svc := NewDepartmentService(repo)
	_, err := svc.Update(context.Background(), 1, nil, repository.ParentUpdate{Set: true, Value: &self})

	require.ErrorIs(t, err, ErrSelfParent)
}

func TestDepartmentService_Delete_InvalidMode(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	repo.EXPECT().Exists(gomock.Any(), uint(1)).Return(true, nil)

	svc := NewDepartmentService(repo)
	err := svc.Delete(context.Background(), 1, 0, "invalid")

	var ve *ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Contains(t, ve.Message, "mode must be")
}

func TestDepartmentService_Delete_ReassignRequiresTarget(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	repo.EXPECT().Exists(gomock.Any(), uint(1)).Return(true, nil)

	svc := NewDepartmentService(repo)
	err := svc.Delete(context.Background(), 1, 0, "reassign")

	var ve *ValidationError
	require.ErrorAs(t, err, &ve)
}

func TestDepartmentService_Delete_ReassignSuccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	repo.EXPECT().Exists(gomock.Any(), uint(1)).Return(true, nil)
	repo.EXPECT().Exists(gomock.Any(), uint(2)).Return(true, nil)
	repo.EXPECT().DeleteReassign(gomock.Any(), uint(1), uint(2)).Return(nil)

	svc := NewDepartmentService(repo)
	err := svc.Delete(context.Background(), 1, 2, "reassign")

	require.NoError(t, err)
}

func TestDepartmentService_Delete_CascadeNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	repo.EXPECT().Exists(gomock.Any(), uint(1)).Return(false, nil)

	svc := NewDepartmentService(repo)
	err := svc.Delete(context.Background(), 1, 0, "cascade")

	require.ErrorIs(t, err, ErrDepNotFound)
}

func TestDepartmentService_Update_EmptyName(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := repomock.NewMockDepartmentRepository(ctrl)

	repo.EXPECT().Exists(gomock.Any(), uint(1)).Return(true, nil)

	svc := NewDepartmentService(repo)
	name := "   "

	_, err := svc.Update(context.Background(), 1, &name, repository.ParentUpdate{})

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrValidation))
}
