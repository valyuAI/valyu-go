package valyu

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Workflow represents a Valyu workflow summary or detail.
type Workflow struct {
	Slug            string           `json:"slug"`
	Version         int              `json:"version,omitempty"`
	Vertical        *string          `json:"vertical,omitempty"`
	Tags            []string         `json:"tags,omitempty"`
	Title           string           `json:"title,omitempty"`
	Subtitle        *string          `json:"subtitle,omitempty"`
	Description     *string          `json:"description,omitempty"`
	Popular         bool             `json:"popular,omitempty"`
	RecommendedMode string           `json:"recommended_mode,omitempty"`
	EstimatedTime   *string          `json:"estimated_time,omitempty"`
	IsValyu         bool             `json:"is_valyu,omitempty"`
	OwnerOrgID      *string          `json:"owner_org_id,omitempty"`
	Variables       []map[string]any `json:"variables,omitempty"`
	Deliverables    []map[string]any `json:"deliverables,omitempty"`
	Prompt          string           `json:"prompt,omitempty"`
	Strategy        string           `json:"strategy,omitempty"`
	ReportFormat    string           `json:"report_format,omitempty"`
	Tools           map[string]any   `json:"tools,omitempty"`
	Changelog       *string          `json:"changelog,omitempty"`
	CreatedAt       string           `json:"created_at,omitempty"`
	UpdatedAt       string           `json:"updated_at,omitempty"`
}

// WorkflowsListOptions filters GET /v1/workflows.
type WorkflowsListOptions struct {
	Vertical string
	Scope    string // "valyu", "org", "all"
	Q        string
	Tags     []string
	Limit    int
	Expand   bool
}

// WorkflowsListResponse is returned by GET /v1/workflows.
type WorkflowsListResponse struct {
	Workflows  []Workflow `json:"workflows"`
	Total      int        `json:"total,omitempty"`
	NextCursor *string    `json:"next_cursor,omitempty"`
	Verticals  []string   `json:"verticals,omitempty"`
}

// WorkflowVersionsResponse is returned by GET /v1/workflows/{slug}/versions.
type WorkflowVersionsResponse struct {
	Slug     string           `json:"slug"`
	Versions []map[string]any `json:"versions"`
}

// WorkflowPreviewRequest configures POST /v1/workflows/{slug}/preview.
type WorkflowPreviewRequest struct {
	WorkflowParams  map[string]any `json:"workflow_params,omitempty"`
	WorkflowVersion *int           `json:"workflow_version,omitempty"`
}

// WorkflowPreviewResponse is returned by POST /v1/workflows/{slug}/preview.
type WorkflowPreviewResponse struct {
	Workflow         *WorkflowRunInfo `json:"workflow,omitempty"`
	Resolved         map[string]any   `json:"resolved,omitempty"`
	EstimatedCredits *float64         `json:"estimated_credits,omitempty"`
}

// WorkflowDeleteResponse is returned by DELETE /v1/workflows/{slug}.
type WorkflowDeleteResponse struct {
	Slug      string `json:"slug"`
	DeletedAt string `json:"deleted_at,omitempty"`
}

// WorkflowsList lists workflows available to your organization.
func (c *Client) WorkflowsList(ctx context.Context, opts *WorkflowsListOptions) (*WorkflowsListResponse, error) {
	q := url.Values{}
	if opts != nil {
		if opts.Vertical != "" {
			q.Set("vertical", opts.Vertical)
		}
		if opts.Scope != "" {
			q.Set("scope", opts.Scope)
		}
		if opts.Q != "" {
			q.Set("q", opts.Q)
		}
		if len(opts.Tags) > 0 {
			q.Set("tags", strings.Join(opts.Tags, ","))
		}
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.Expand {
			q.Set("expand", "true")
		}
	}
	var resp WorkflowsListResponse
	if err := c.doJSON(ctx, http.MethodGet, "/workflows", q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// WorkflowsGet fetches a workflow detail (pass version <= 0 for current).
func (c *Client) WorkflowsGet(ctx context.Context, slug string, version int) (*Workflow, error) {
	q := url.Values{}
	if version > 0 {
		q.Set("version", strconv.Itoa(version))
	}
	var resp Workflow
	if err := c.doJSON(ctx, http.MethodGet, "/workflows/"+url.PathEscape(slug), q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// WorkflowsVersions lists version history for a workflow.
func (c *Client) WorkflowsVersions(ctx context.Context, slug string) (*WorkflowVersionsResponse, error) {
	var resp WorkflowVersionsResponse
	if err := c.doJSON(ctx, http.MethodGet, "/workflows/"+url.PathEscape(slug)+"/versions", nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// WorkflowsPreview resolves a workflow template with variables without running a task.
func (c *Client) WorkflowsPreview(ctx context.Context, slug string, req *WorkflowPreviewRequest) (*WorkflowPreviewResponse, error) {
	var resp WorkflowPreviewResponse
	if err := c.doJSON(ctx, http.MethodPost, "/workflows/"+url.PathEscape(slug)+"/preview", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// WorkflowsCreate creates a new organization workflow.
func (c *Client) WorkflowsCreate(ctx context.Context, body map[string]any) (*Workflow, error) {
	var resp Workflow
	if err := c.doJSON(ctx, http.MethodPost, "/workflows", nil, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// WorkflowsUpdate updates a workflow's metadata or publishes a new version.
func (c *Client) WorkflowsUpdate(ctx context.Context, slug string, body map[string]any) (*Workflow, error) {
	var resp Workflow
	if err := c.doJSON(ctx, http.MethodPatch, "/workflows/"+url.PathEscape(slug), nil, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// WorkflowsDelete soft-deletes an organization workflow.
func (c *Client) WorkflowsDelete(ctx context.Context, slug string) (*WorkflowDeleteResponse, error) {
	var resp WorkflowDeleteResponse
	if err := c.doJSON(ctx, http.MethodDelete, "/workflows/"+url.PathEscape(slug), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
