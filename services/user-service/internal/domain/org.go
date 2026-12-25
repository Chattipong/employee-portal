package domain

import "strings"

// Department and Position are catalog entries (owned by the catalog service).
type Department struct {
	ID     string
	Name   string
	Active bool
}

type Position struct {
	ID           string
	DepartmentID string
	Name         string
	Active       bool
}

// OrgCatalog is the catalog's departments and positions, keyed by id.
type OrgCatalog struct {
	Departments map[string]Department
	Positions   map[string]Position
}

// ChangeOrg moves the user to a department and position (nil = keep). The
// resulting pair must belong together; a newly chosen entry must be active,
// while the one already held may have been deactivated since. History records
// the names, not the ids.
func (u *User) ChangeOrg(departmentID, positionID *string, c OrgCatalog) ([]FieldChange, error) {
	dept, pos := u.DepartmentID, u.PositionID
	if departmentID != nil {
		dept = *departmentID
	}
	if positionID != nil {
		pos = *positionID
	}
	if dept == u.DepartmentID && pos == u.PositionID {
		return nil, nil
	}
	d, ok := c.Departments[dept]
	if !ok || (dept != u.DepartmentID && !d.Active) {
		return nil, &ValidationError{"departmentId", "unknown or inactive department"}
	}
	p, ok := c.Positions[pos]
	if !ok || (pos != u.PositionID && !p.Active) {
		return nil, &ValidationError{"positionId", "unknown or inactive position"}
	}
	if !strings.EqualFold(p.DepartmentID, dept) {
		return nil, &ValidationError{"positionId", "does not belong to the selected department"}
	}
	var changes []FieldChange
	if dept != u.DepartmentID {
		changes = append(changes, FieldChange{Field: "department", OldValue: c.Departments[u.DepartmentID].Name, NewValue: d.Name})
		u.DepartmentID = dept
	}
	if pos != u.PositionID {
		changes = append(changes, FieldChange{Field: "position", OldValue: c.Positions[u.PositionID].Name, NewValue: p.Name})
		u.PositionID = pos
	}
	return changes, nil
}
