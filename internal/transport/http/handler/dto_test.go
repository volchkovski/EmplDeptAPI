package handler

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/volchkovski/empl-dept-api/internal/models"
)

func TestToDepartmentDetailResponse(t *testing.T) {
	t.Parallel()

	now := time.Now()
	root := &models.Department{
		ID:        1,
		Name:      "Root",
		CreatedAt: now,
		Employees: []models.Employee{{ID: 10, FullName: "Alice", DepartmentID: 1}},
		Children: []models.Department{
			{
				ID:        2,
				Name:      "Child",
				ParentID:  ptrUint(1),
				CreatedAt: now,
				Employees: []models.Employee{{ID: 11, FullName: "Bob", DepartmentID: 2}},
			},
		},
	}

	resp := toDepartmentDetailResponse(root, true)
	require.Equal(t, uint(1), resp.Department.ID)
	require.Len(t, resp.Employees, 1)
	assert.Equal(t, "Alice", resp.Employees[0].FullName)
	require.Len(t, resp.Children, 1)
	assert.Equal(t, "Child", resp.Children[0].Department.Name)
	require.Len(t, resp.Children[0].Employees, 1)
}

func TestToDepartmentDetailResponse_WithoutEmployees(t *testing.T) {
	t.Parallel()

	root := &models.Department{
		ID:   1,
		Name: "Root",
		Employees: []models.Employee{
			{ID: 10, FullName: "Hidden"},
		},
	}

	resp := toDepartmentDetailResponse(root, false)
	assert.Empty(t, resp.Employees)
}

func ptrUint(v uint) *uint { return &v }
