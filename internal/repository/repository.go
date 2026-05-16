//go:generate go run go.uber.org/mock/mockgen@latest -destination=mock/repository_mock.go -package=mock . DepartmentRepository,EmployeeRepository

package repository

import (
	"context"

	"github.com/volchkovski/empl-dept-api/internal/models"
)

type DepartmentRepository interface {
	CreateDepartment(ctx context.Context, d *models.Department) (*models.Department, error)
	GetByID(ctx context.Context, id uint) (*models.Department, error)
	GetTree(ctx context.Context, id uint, depth int, withEmployees bool) (*models.Department, error)
	Update(ctx context.Context, id uint, name *string, parent ParentUpdate) (*models.Department, error)
	DeleteCascade(ctx context.Context, id uint) error
	DeleteReassign(ctx context.Context, id, reassignToID uint) error
	Exists(ctx context.Context, id uint) (bool, error)
	IsDescendant(ctx context.Context, ancestorID, descendantID uint) (bool, error)
}

type EmployeeRepository interface {
	CreateEmployee(ctx context.Context, e *models.Employee) (*models.Employee, error)
}

type ParentUpdate struct {
	Set   bool
	Value *uint
}
