// Package catalog is the HTTP client for the catalog service.
package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/employee-portal/user-service/internal/usecase"
)

type Client struct {
	baseURL string
	http    *http.Client
}

var (
	_ usecase.SkillCatalog = (*Client)(nil)
	_ usecase.OrgCatalog   = (*Client)(nil)
)

func NewClient(baseURL string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 5 * time.Second}}
}

type itemDTO struct {
	ID           string `json:"id"`
	DepartmentID string `json:"departmentId"` // positions only
	Name         string `json:"name"`
	IsActive     bool   `json:"isActive"`
}

// list calls GET {base}/api/v1/{kind}?include_inactive=true and expects the catalog envelope, whose data is a JSON array.
func (c *Client) list(ctx context.Context, kind string) ([]itemDTO, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/"+kind+"?include_inactive=true", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrCatalogUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", domain.ErrCatalogUnavailable, resp.StatusCode)
	}
	var body struct {
		Data []itemDTO `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("%w: bad response: %v", domain.ErrCatalogUnavailable, err)
	}
	items := body.Data
	for i := range items {
		items[i].ID = strings.ToLower(items[i].ID)
		items[i].DepartmentID = strings.ToLower(items[i].DepartmentID)
	}
	return items, nil
}

func (c *Client) ListSkills(ctx context.Context) ([]domain.Skill, error) {
	items, err := c.list(ctx, "skills")
	if err != nil {
		return nil, err
	}
	out := make([]domain.Skill, len(items))
	for i, d := range items {
		out[i] = domain.Skill{ID: d.ID, Name: d.Name, Active: d.IsActive}
	}
	return out, nil
}

// Org returns every department and position, inactive ones included.
func (c *Client) Org(ctx context.Context) (domain.OrgCatalog, error) {
	org := domain.OrgCatalog{Departments: map[string]domain.Department{}, Positions: map[string]domain.Position{}}
	departments, err := c.list(ctx, "departments")
	if err != nil {
		return org, err
	}
	positions, err := c.list(ctx, "positions")
	if err != nil {
		return org, err
	}
	for _, d := range departments {
		org.Departments[d.ID] = domain.Department{ID: d.ID, Name: d.Name, Active: d.IsActive}
	}
	for _, p := range positions {
		org.Positions[p.ID] = domain.Position{ID: p.ID, DepartmentID: p.DepartmentID, Name: p.Name, Active: p.IsActive}
	}
	return org, nil
}
