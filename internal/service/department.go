package service

import (
	"context"
	"errors"

	"github.com/volchkovski/empl-dept-api/internal/models"
	"github.com/volchkovski/empl-dept-api/internal/repository"
)

type DepartmentService struct {
	repo repository.DepartmentRepository
}

func NewDepartmentService(repo repository.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) Create(ctx context.Context, name string, parentID *uint) (*models.Department, error) {
	name, err := trimRequired("name", name)
	if err != nil {
		return nil, err
	}
	if parentID != nil {
		if *parentID == 0 {
			return nil, &ValidationError{Message: "parent_id must be a positive integer"}
		}
		exists, err := s.repo.Exists(ctx, *parentID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrDepNotFound
		}
	}
	d := &models.Department{Name: name, ParentID: parentID}
	created, err := s.repo.CreateDepartment(ctx, d)
	if err != nil {
		if errors.Is(err, repository.ErrDepNameExistsInParent) {
			return nil, ErrDepNameExistsInParent
		}
		return nil, err
	}
	return created, nil
}

func (s *DepartmentService) GetByID(ctx context.Context, depID uint, depth int, withEmpl bool) (*models.Department, error) {
	d, err := s.repo.GetTree(ctx, depID, depth, withEmpl)
	if err != nil {
		if errors.Is(err, repository.ErrDepNotFound) {
			return nil, ErrDepNotFound
		}
		return nil, err
	}
	return d, nil
}

func (s *DepartmentService) Update(ctx context.Context, depID uint, name *string, parent repository.ParentUpdate) (*models.Department, error) {
	exists, err := s.repo.Exists(ctx, depID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrDepNotFound
	}

	var trimmedName *string
	if name != nil {
		n, err := trimRequired("name", *name)
		if err != nil {
			return nil, err
		}
		trimmedName = &n
	}

	if parent.Set {
		if parent.Value != nil {
			if *parent.Value == depID {
				return nil, ErrSelfParent
			}
			if *parent.Value == 0 {
				return nil, &ValidationError{Message: "parent_id must be a positive integer"}
			}
			ok, err := s.repo.Exists(ctx, *parent.Value)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, ErrDepNotFound
			}
			isDesc, err := s.repo.IsDescendant(ctx, depID, *parent.Value)
			if err != nil {
				return nil, err
			}
			if isDesc {
				return nil, ErrCycle
			}
		}
	}

	updated, err := s.repo.Update(ctx, depID, trimmedName, parent)
	if err != nil {
		if errors.Is(err, repository.ErrDepNameExistsInParent) {
			return nil, ErrDepNameExistsInParent
		}
		if errors.Is(err, repository.ErrDepNotFound) {
			return nil, ErrDepNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (s *DepartmentService) Delete(ctx context.Context, depID, reassignToID uint, mode string) error {
	exists, err := s.repo.Exists(ctx, depID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrDepNotFound
	}

	switch mode {
	case "cascade":
		return s.repo.DeleteCascade(ctx, depID)
	case "reassign":
		if reassignToID == 0 {
			return &ValidationError{Message: "reassign_to_department_id is required when mode=reassign"}
		}
		if reassignToID == depID {
			return &ValidationError{Message: "reassign_to_department_id cannot be the same as deleted department"}
		}
		ok, err := s.repo.Exists(ctx, reassignToID)
		if err != nil {
			return err
		}
		if !ok {
			return ErrDepNotFound
		}
		return s.repo.DeleteReassign(ctx, depID, reassignToID)
	default:
		return &ValidationError{Message: "mode must be cascade or reassign"}
	}
}
