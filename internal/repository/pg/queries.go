package pg

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/volchkovski/empl-dept-api/internal/models"
	"github.com/volchkovski/empl-dept-api/internal/repository"
	"gorm.io/gorm"
)

func mapErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return repository.ErrDepNotFound
	}
	return err
}

func (pg *Pg) Exists(ctx context.Context, id uint) (bool, error) {
	var count int64
	if err := pg.db.WithContext(ctx).Model(&models.Department{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (pg *Pg) CreateDepartment(ctx context.Context, d *models.Department) (*models.Department, error) {
	if err := pg.db.WithContext(ctx).Create(d).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, repository.ErrDepNameExistsInParent
		}
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation {
			return nil, repository.ErrDepNotFound
		}
		return nil, fmt.Errorf("create department: %w", err)
	}
	return d, nil
}

func (pg *Pg) GetByID(ctx context.Context, id uint) (*models.Department, error) {
	d := new(models.Department)
	if err := pg.db.WithContext(ctx).First(d, id).Error; err != nil {
		return nil, mapErr(err)
	}
	return d, nil
}

func (pg *Pg) GetTree(ctx context.Context, id uint, depth int, withEmployees bool) (*models.Department, error) {
	d, err := pg.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := pg.preloadDepartment(ctx, d, depth, withEmployees); err != nil {
		return nil, fmt.Errorf("preload department tree: %w", err)
	}
	return d, nil
}

func (pg *Pg) preloadDepartment(ctx context.Context, d *models.Department, depth int, withEmployees bool) error {
	if withEmployees {
		if err := pg.loadEmployees(ctx, d); err != nil {
			return err
		}
	}
	if depth <= 1 {
		return nil
	}
	if err := pg.db.WithContext(ctx).
		Where("parent_id = ?", d.ID).
		Find(&d.Children).Error; err != nil {
		return err
	}
	for i := range d.Children {
		if err := pg.preloadDepartment(ctx, &d.Children[i], depth-1, withEmployees); err != nil {
			return err
		}
	}
	return nil
}

func (pg *Pg) loadEmployees(ctx context.Context, d *models.Department) error {
	return pg.db.WithContext(ctx).
		Where("department_id = ?", d.ID).
		Order("created_at ASC, full_name ASC").
		Find(&d.Employees).Error
}

func (pg *Pg) Update(ctx context.Context, id uint, name *string, parent repository.ParentUpdate) (*models.Department, error) {
	d, err := pg.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{}
	if name != nil {
		updates["name"] = *name
	}
	if parent.Set {
		updates["parent_id"] = parent.Value
	}
	if len(updates) == 0 {
		return d, nil
	}
	if err := pg.db.WithContext(ctx).Model(d).Updates(updates).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case pgerrcode.UniqueViolation:
				return nil, repository.ErrDepNameExistsInParent
			case pgerrcode.ForeignKeyViolation:
				return nil, repository.ErrDepNotFound
			}
		}
		return nil, fmt.Errorf("update department: %w", err)
	}
	return pg.GetByID(ctx, id)
}

func (pg *Pg) IsDescendant(ctx context.Context, ancestorID, nodeID uint) (bool, error) {
	if ancestorID == nodeID {
		return true, nil
	}
	current := nodeID
	seen := make(map[uint]struct{})
	for {
		d, err := pg.GetByID(ctx, current)
		if err != nil {
			if errors.Is(err, repository.ErrDepNotFound) {
				return false, nil
			}
			return false, err
		}
		if d.ParentID == nil {
			return false, nil
		}
		parent := *d.ParentID
		if parent == ancestorID {
			return true, nil
		}
		if _, ok := seen[parent]; ok {
			return false, nil
		}
		seen[parent] = struct{}{}
		current = parent
	}
}

func (pg *Pg) DeleteCascade(ctx context.Context, id uint) error {
	res := pg.db.WithContext(ctx).Delete(&models.Department{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete department cascade: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return repository.ErrDepNotFound
	}
	return nil
}

func (pg *Pg) DeleteReassign(ctx context.Context, id, reassignToID uint) error {
	return pg.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		d := new(models.Department)
		if err := tx.First(d, id).Error; err != nil {
			return mapErr(err)
		}
		if err := tx.Model(&models.Employee{}).
			Where("department_id = ?", id).
			Update("department_id", reassignToID).Error; err != nil {
			return fmt.Errorf("reassign employees: %w", err)
		}
		if d.ParentID != nil {
			if err := tx.Model(&models.Department{}).
				Where("parent_id = ?", id).
				Update("parent_id", d.ParentID).Error; err != nil {
				return fmt.Errorf("reparent children: %w", err)
			}
		} else {
			if err := tx.Model(&models.Department{}).
				Where("parent_id = ?", id).
				Update("parent_id", nil).Error; err != nil {
				return fmt.Errorf("reparent children to root: %w", err)
			}
		}
		res := tx.Delete(&models.Department{}, id)
		if res.Error != nil {
			return fmt.Errorf("delete department: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return repository.ErrDepNotFound
		}
		return nil
	})
}

func (pg *Pg) CreateEmployee(ctx context.Context, e *models.Employee) (*models.Employee, error) {
	if err := pg.db.WithContext(ctx).Create(e).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation {
			return nil, repository.ErrDepNotFound
		}
		return nil, fmt.Errorf("create employee: %w", err)
	}
	return e, nil
}
