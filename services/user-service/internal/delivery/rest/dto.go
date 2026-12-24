// Package rest is the HTTP delivery layer (Gin); no business rules here.
package rest

import (
	"time"

	"github.com/employee-portal/user-service/internal/domain"
)

// updateProfileRequest is the whitelist of editable fields.
type updateProfileRequest struct {
	MobilePhone *string `json:"mobile_phone"`
	Address     *string `json:"address"`
}

type profileResponse struct {
	ID           string    `json:"id"`
	EmployeeCode string    `json:"employee_code"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Email        string    `json:"email"`
	MobilePhone  string    `json:"mobile_phone"`
	Address      string    `json:"address"`
	PhotoURL     string    `json:"photo_url"`
	DepartmentID string    `json:"department_id"`
	PositionID   string    `json:"position_id"`
	SkillIDs     []string  `json:"skill_ids"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// toProfile builds the profile read model: the employee plus the account's
// email (owned by the User) and the stored photo key turned into a public URL.
func toProfile(e *domain.Employee, email string, photoURL func(key string) string) profileResponse {
	skills := e.SkillIDs
	if skills == nil {
		skills = []string{}
	}
	return profileResponse{
		ID: e.ID, EmployeeCode: e.EmployeeCode, FirstName: e.FirstName, LastName: e.LastName,
		Email: email, MobilePhone: e.MobilePhone, Address: e.Address, PhotoURL: photoURLOf(e.PhotoURL, photoURL),
		DepartmentID: e.DepartmentID, PositionID: e.PositionID, SkillIDs: skills, UpdatedAt: e.UpdatedAt,
	}
}

type updateSkillsRequest struct {
	SkillIDs []string `json:"skill_ids"`
}

func photoURLOf(key string, f func(string) string) string {
	if key == "" || f == nil {
		return ""
	}
	return f(key)
}

type errorResponse struct {
	Error string `json:"error"`
}
