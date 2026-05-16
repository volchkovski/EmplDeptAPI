package service

import (
	"context"
	"errors"
	"time"

	"github.com/volchkovski/empl-dept-api/internal/models"
	"github.com/volchkovski/empl-dept-api/internal/repository"
)

type EmployeeService struct {
	deptRepo repository.DepartmentRepository
	empRepo  repository.EmployeeRepository
}

func NewEmployeeService(deptRepo repository.DepartmentRepository, empRepo repository.EmployeeRepository) *EmployeeService {
	return &EmployeeService{deptRepo: deptRepo, empRepo: empRepo}
}

func (s *EmployeeService) Create(ctx context.Context, departmentID uint, fullName, position string, hiredAt *time.Time) (*models.Employee, error) {
	fullName, err := trimRequired("full_name", fullName)
	if err != nil {
		return nil, err
	}
	position, err = trimRequired("position", position)
	if err != nil {
		return nil, err
	}

	exists, err := s.deptRepo.Exists(ctx, departmentID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrDepNotFound
	}

	e := &models.Employee{
		DepartmentID: departmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}
	created, err := s.empRepo.CreateEmployee(ctx, e)
	if err != nil {
		if errors.Is(err, repository.ErrDepNotFound) {
			return nil, ErrDepNotFound
		}
		return nil, err
	}
	return created, nil
}
