// Package rest is the HTTP delivery layer (Gin); no business rules here.
package rest

import (
	"time"

	"github.com/employee-portal/user-service/internal/domain"
)

// updateProfileRequest is the whitelist of editable fields.
type updateProfileRequest struct {
	MobilePhone *string `json:"mobilePhone"`
	Address     *string `json:"address"`
	// catalog ids
	DepartmentID *string `json:"departmentId"`
	PositionID   *string `json:"positionId"`
}

type profileResponse struct {
	ID           string    `json:"id"`
	EmployeeCode string    `json:"employeeCode"`
	FirstName    string    `json:"firstName"`
	LastName     string    `json:"lastName"`
	Email        string    `json:"email"`
	MobilePhone  string    `json:"mobilePhone"`
	Address      string    `json:"address"`
	PhotoURL     string    `json:"photoUrl"`
	DepartmentID string    `json:"departmentId"`
	PositionID   string    `json:"positionId"`
	SkillIDs     []string  `json:"skillIds"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// toProfile exposes the profile part of the user (never the password hash) and
// turns the stored photo key into a public URL.
func toProfile(u *domain.User, photoURL func(key string) string) profileResponse {
	skills := u.SkillIDs
	if skills == nil {
		skills = []string{}
	}
	return profileResponse{
		ID: u.ID, EmployeeCode: u.EmployeeCode, FirstName: u.FirstName, LastName: u.LastName,
		Email: u.Email.String(), MobilePhone: u.MobilePhone, Address: u.Address, PhotoURL: photoURLOf(u.PhotoURL, photoURL),
		DepartmentID: u.DepartmentID, PositionID: u.PositionID, SkillIDs: skills, UpdatedAt: u.UpdatedAt,
	}
}

type updateSkillsRequest struct {
	SkillIDs []string `json:"skillIds"`
}

func photoURLOf(key string, f func(string) string) string {
	if key == "" || f == nil {
		return ""
	}
	return f(key)
}
