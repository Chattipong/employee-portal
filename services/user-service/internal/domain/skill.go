package domain

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	EventSkillsUpdated = "EmployeeSkillsUpdated"
	MaxSkills          = 50
)

// ErrCatalogUnavailable is returned when the skill catalog cannot be reached.
var ErrCatalogUnavailable = errors.New("skill catalog unavailable")

// Skill is a catalog entry (owned by the catalog service).
type Skill struct {
	ID     string
	Name   string
	Active bool
}

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// NormalizeSkillIDs lower-cases, validates and de-duplicates ids, keeping order.
func NormalizeSkillIDs(ids []string) ([]string, error) {
	out := make([]string, 0, len(ids))
	seen := map[string]bool{}
	for _, raw := range ids {
		id := strings.ToLower(strings.TrimSpace(raw))
		if !uuidPattern.MatchString(id) {
			return nil, &ValidationError{"skill_ids", "must contain valid skill ids"}
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) > MaxSkills {
		return nil, &ValidationError{"skill_ids", fmt.Sprintf("at most %d skills allowed", MaxSkills)}
	}
	return out, nil
}

// ReplaceSkills sets the employee's skills. Newly added skills must exist in
// the catalog and be active; skills already held are kept even if the catalog
// has since deactivated them. It returns nil when nothing changed.
func (e *Employee) ReplaceSkills(ids []string, catalog map[string]Skill) (*FieldChange, error) {
	have := map[string]bool{}
	for _, id := range e.SkillIDs {
		have[id] = true
	}
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
		if have[id] {
			continue
		}
		if s, ok := catalog[id]; !ok || !s.Active {
			return nil, &ValidationError{"skill_ids", "unknown or inactive skill " + id}
		}
	}
	if len(have) == len(want) {
		same := true
		for id := range want {
			same = same && have[id]
		}
		if same {
			return nil, nil
		}
	}
	change := &FieldChange{Field: "skills", OldValue: skillNames(e.SkillIDs, catalog), NewValue: skillNames(ids, catalog)}
	e.SkillIDs = ids
	return change, nil
}

func skillNames(ids []string, catalog map[string]Skill) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if s, ok := catalog[id]; ok && s.Name != "" {
			names = append(names, s.Name)
		} else {
			names = append(names, id)
		}
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}
