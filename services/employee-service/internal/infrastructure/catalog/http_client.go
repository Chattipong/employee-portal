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

	"github.com/employee-portal/employee-service/internal/domain"
	"github.com/employee-portal/employee-service/internal/usecase"
)

type Client struct {
	baseURL string
	http    *http.Client
}

var _ usecase.SkillCatalog = (*Client)(nil)

func NewClient(baseURL string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 5 * time.Second}}
}

type skillDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

// ListSkills calls GET {base}/api/v1/skills?include_inactive=true and expects a JSON array.
func (c *Client) ListSkills(ctx context.Context) ([]domain.Skill, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/skills?include_inactive=true", nil)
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
	var dtos []skillDTO
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&dtos); err != nil {
		return nil, fmt.Errorf("%w: bad response: %v", domain.ErrCatalogUnavailable, err)
	}
	out := make([]domain.Skill, len(dtos))
	for i, d := range dtos {
		out[i] = domain.Skill{ID: strings.ToLower(d.ID), Name: d.Name, Active: d.IsActive}
	}
	return out, nil
}
