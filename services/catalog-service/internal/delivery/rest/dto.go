// Package rest is the HTTP delivery layer (Gin); no business rules here.
package rest

import "github.com/employee-portal/catalog-service/internal/domain"

type skillResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}

type departmentResponse = skillResponse

type positionResponse struct {
	ID           string  `json:"id"`
	DepartmentID string  `json:"department_id"`
	Name         string  `json:"name"`
	Description  *string `json:"description"`
	IsActive     bool    `json:"is_active"`
}

type createSkillRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type updateSkillRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toSkill(s domain.Skill) skillResponse {
	return skillResponse{ID: s.ID, Name: s.Name, Description: nullable(s.Description), IsActive: s.IsActive}
}

func toSkills(in []domain.Skill) []skillResponse {
	out := make([]skillResponse, len(in)) // never null in JSON
	for i, s := range in {
		out[i] = toSkill(s)
	}
	return out
}

func toDepartments(in []domain.Department) []departmentResponse {
	out := make([]departmentResponse, len(in))
	for i, d := range in {
		out[i] = departmentResponse{ID: d.ID, Name: d.Name, Description: nullable(d.Description), IsActive: d.IsActive}
	}
	return out
}

func toPositions(in []domain.Position) []positionResponse {
	out := make([]positionResponse, len(in))
	for i, p := range in {
		out[i] = positionResponse{ID: p.ID, DepartmentID: p.DepartmentID, Name: p.Name, Description: nullable(p.Description), IsActive: p.IsActive}
	}
	return out
}
