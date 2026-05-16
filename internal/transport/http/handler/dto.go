package handler

import (
	"time"

	"github.com/volchkovski/empl-dept-api/internal/models"
)

type departmentJSON struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	ParentID  *uint     `json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
}

type departmentDetailResponse struct {
	Department departmentJSON  `json:"department"`
	Employees  []models.Employee `json:"employees"`
	Children   []departmentDetailResponse `json:"children"`
}

func toDepartmentJSON(d models.Department) departmentJSON {
	return departmentJSON{
		ID:        d.ID,
		Name:      d.Name,
		ParentID:  d.ParentID,
		CreatedAt: d.CreatedAt,
	}
}

func toDepartmentDetailResponse(d *models.Department, withEmployees bool) departmentDetailResponse {
	resp := departmentDetailResponse{
		Department: toDepartmentJSON(*d),
		Employees:  []models.Employee{},
		Children:   []departmentDetailResponse{},
	}
	if withEmployees && len(d.Employees) > 0 {
		resp.Employees = d.Employees
	}
	for i := range d.Children {
		resp.Children = append(resp.Children, toDepartmentDetailResponse(&d.Children[i], withEmployees))
	}
	return resp
}
