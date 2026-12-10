package valyu

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// DeepResearchSearchConfig configures search scope for DeepResearch and Batch tasks.
type DeepResearchSearchConfig struct {
	SearchType            string             `json:"search_type,omitempty"`
	IncludedSources       []string           `json:"included_sources,omitempty"`
	ExcludedSources       []string           `json:"excluded_sources,omitempty"`
	SourceBiases          map[string]float64 `json:"source_biases,omitempty"`
	StartDate             string             `json:"start_date,omitempty"`
	EndDate               string             `json:"end_date,omitempty"`
	HistoricalCache       *bool              `json:"historical_cache,omitempty"`
	HistoricalCacheStrict string             `json:"historical_cache_strict,omitempty"`
	Category              string             `json:"category,omitempty"`
	CountryCode           string             `json:"country_code,omitempty"`
}

// FileAttachment attaches a base64 file or data URL to a DeepResearch task.
type FileAttachment struct {
	Data      string `json:"data"`
	Filename  string `json:"filename"`
	MediaType string `json:"mediaType"`
	Context   string `json:"context,omitempty"`
}

// CoverArt configures custom PDF cover art for a DeepResearch report.
type CoverArt struct {
	Kind      string `json:"kind,omitempty"`
	Data      string `json:"data,omitempty"`
	URL       string `json:"url,omitempty"`
	Filename  string `json:"filename,omitempty"`
	MediaType string `json:"mediaType,omitempty"`
}

// MCPServerConfig configures an MCP server for a DeepResearch task.
type MCPServerConfig struct {
	URL          string         `json:"url"`
	Name         string         `json:"name,omitempty"`
	ToolPrefix   string         `json:"tool_prefix,omitempty"`
	Auth         map[string]any `json:"auth,omitempty"`
	AllowedTools []string       `json:"allowed_tools,omitempty"`
}

// Deliverable specifies a file deliverable (csv, xlsx, pptx, docx, pdf).
type Deliverable struct {
	Type           string   `json:"type"`
	Description    string   `json:"description"`
	Columns        []string `json:"columns,omitempty"`
	IncludeHeaders *bool    `json:"includeHeaders,omitempty"`
	SheetName      string   `json:"sheetName,omitempty"`
	Slides         int      `json:"slides,omitempty"`
	Template       string   `json:"template,omitempty"`
}

// HitlConfig enables human-in-the-loop checkpoints on a DeepResearch task.
type HitlConfig struct {
	PlanningQuestions *bool `json:"planning_questions,omitempty"`
	PlanReview        *bool `json:"plan_review,omitempty"`
	SourceReview      *bool `json:"source_review,omitempty"`
	OutlineReview     *bool `json:"outline_review,omitempty"`
}

// DeepResearchCreateRequest configures POST /v1/deepresearch/tasks.
type DeepResearchCreateRequest struct {
	Query             string                    `json:"query,omitempty"`
	Mode              string                    `json:"mode,omitempty"` // "instant", "fast", "standard", "heavy", "max"
	OutputFormats     []any                     `json:"output_formats,omitempty"`
	Skills            []string                  `json:"skills,omitempty"`
	ResearchStrategy  string                    `json:"research_strategy,omitempty"`
	ReportFormat      string                    `json:"report_format,omitempty"`
	Search            *DeepResearchSearchConfig `json:"search,omitempty"`
	URLs              []string                  `json:"urls,omitempty"`
	Files             []FileAttachment          `json:"files,omitempty"`
	Deliverables      []any                     `json:"deliverables,omitempty"`
	MCPServers        []MCPServerConfig         `json:"mcp_servers,omitempty"`
	Tools             map[string]any            `json:"tools,omitempty"`
	PreviousReports   []string                  `json:"previous_reports,omitempty"`
	WebhookURL        string                    `json:"webhook_url,omitempty"`
	AlertEmail        any                       `json:"alert_email,omitempty"`
	BrandCollectionID string                    `json:"brand_collection_id,omitempty"`
	CoverArt          *CoverArt                 `json:"cover_art,omitempty"`
	Metadata          map[string]any            `json:"metadata,omitempty"`
	Hitl              *HitlConfig               `json:"hitl,omitempty"`
	WorkflowID        string                    `json:"workflow_id,omitempty"`
	WorkflowParams    map[string]any            `json:"workflow_params,omitempty"`
	WorkflowVersion   *int                      `json:"workflow_version,omitempty"`
}

// WorkflowRunInfo identifies the workflow used to start a DeepResearch task.
type WorkflowRunInfo struct {
	Slug    string `json:"slug,omitempty"`
	Version int    `json:"version,omitempty"`
}

// DeepResearchCreateResponse is returned by POST /v1/deepresearch/tasks.
type DeepResearchCreateResponse struct {
	DeepResearchID string            `json:"deepresearch_id,omitempty"`
	Status         string            `json:"status,omitempty"`
	Mode           string            `json:"mode,omitempty"`
	ResearchMode   string            `json:"research_mode,omitempty"`
	CreatedAt      json.RawMessage   `json:"created_at,omitempty"`
	Metadata       map[string]any    `json:"metadata,omitempty"`
	Public         *bool             `json:"public,omitempty"`
	WebhookSecret  string            `json:"webhook_secret,omitempty"`
	Message        string            `json:"message,omitempty"`
	Workflow       *WorkflowRunInfo  `json:"workflow,omitempty"`
	Warnings       []ResponseWarning `json:"warnings,omitempty"`
}

// DeepResearchProgress tracks step progress for a running task.
type DeepResearchProgress struct {
	CurrentStep int `json:"current_step"`
	TotalSteps  int `json:"total_steps"`
}

// Interaction represents an active HITL checkpoint on a paused task.
type Interaction struct {
	InteractionID    string         `json:"interaction_id"`
	Type             string         `json:"type"`
	Data             map[string]any `json:"data"`
	CreatedAt        int64          `json:"created_at"`
	TimeoutMS        int64          `json:"timeout_ms"`
	ExpectedResponse map[string]any `json:"expected_response,omitempty"`
}

// DeepResearchStatusResponse is returned by GET /v1/deepresearch/tasks/{id}/status.
type DeepResearchStatusResponse struct {
	DeepResearchID        string                `json:"deepresearch_id,omitempty"`
	Status                string                `json:"status,omitempty"`
	Query                 string                `json:"query,omitempty"`
	Mode                  string                `json:"mode,omitempty"`
	ResearchMode          string                `json:"research_mode,omitempty"`
	OutputFormats         []any                 `json:"output_formats,omitempty"`
	ResearchOutputFormats []any                 `json:"research_output_formats,omitempty"`
	CreatedAt             json.RawMessage       `json:"created_at,omitempty"`
	CompletedAt           json.RawMessage       `json:"completed_at,omitempty"`
	Public                *bool                 `json:"public,omitempty"`
	Progress              *DeepResearchProgress `json:"progress,omitempty"`
	Messages              []any                 `json:"messages,omitempty"`
	Output                json.RawMessage       `json:"output,omitempty"`
	OutputType            string                `json:"output_type,omitempty"`
	Title                 string                `json:"title,omitempty"`
	TotalWordCount        *int64                `json:"total_word_count,omitempty"`
	PDFURL                string                `json:"pdf_url,omitempty"`
	Images                []map[string]any      `json:"images,omitempty"`
	Deliverables          []map[string]any      `json:"deliverables,omitempty"`
	PendingDeliverables   []map[string]any      `json:"pending_deliverables,omitempty"`
	Sources               []map[string]any      `json:"sources,omitempty"`
	Cost                  *float64              `json:"cost,omitempty"`
	CostCredits           *float64              `json:"cost_credits,omitempty"`
	Usage                 map[string]any        `json:"usage,omitempty"`
	CostBreakdown         map[string]any        `json:"cost_breakdown,omitempty"`
	CostDetail            map[string]any        `json:"cost_detail,omitempty"`
	Tools                 map[string]any        `json:"tools,omitempty"`
	BatchID               string                `json:"batch_id,omitempty"`
	BatchTaskID           string                `json:"batch_task_id,omitempty"`
	Interaction           *Interaction          `json:"interaction,omitempty"`
	HitlHistory           []map[string]any      `json:"hitl_history,omitempty"`
	Warnings              []ResponseWarning     `json:"warnings,omitempty"`
	Error                 string                `json:"error,omitempty"`
	ErrorCode             string                `json:"error_code,omitempty"`
}

// DeepResearchTaskListItem is one item from GET /v1/deepresearch/list.
type DeepResearchTaskListItem struct {
	DeepResearchID string          `json:"deepresearch_id"`
	Query          string          `json:"query"`
	Title          string          `json:"title,omitempty"`
	Status         string          `json:"status"`
	CreatedAt      json.RawMessage `json:"created_at"`
	Public         *bool           `json:"public,omitempty"`
}

// DeepResearchListResponse is returned by GET /v1/deepresearch/list.
type DeepResearchListResponse struct {
	Data []DeepResearchTaskListItem `json:"data"`
}

// DeepResearchOperationResponse is returned by update, cancel, and delete.
type DeepResearchOperationResponse struct {
	Message        string `json:"message,omitempty"`
	DeepResearchID string `json:"deepresearch_id,omitempty"`
	Public         *bool  `json:"public,omitempty"`
	Status         string `json:"status,omitempty"`
}

// DeepResearchAsset holds a downloaded binary asset.
type DeepResearchAsset struct {
	Data        []byte
	ContentType string
}

// DeepResearchCreate starts a DeepResearch task (POST /v1/deepresearch/tasks).
func (c *Client) DeepResearchCreate(ctx context.Context, req *DeepResearchCreateRequest) (*DeepResearchCreateResponse, error) {
	var resp DeepResearchCreateResponse
	if err := c.doJSON(ctx, http.MethodPost, "/deepresearch/tasks", nil, req, &resp); err != nil {
		return nil, err
	}
	if resp.Mode == "" && resp.ResearchMode != "" {
		resp.Mode = resp.ResearchMode
	}
	return &resp, nil
}

// DeepResearchStatus fetches the current status of a task.
func (c *Client) DeepResearchStatus(ctx context.Context, taskID string) (*DeepResearchStatusResponse, error) {
	var resp DeepResearchStatusResponse
	if err := c.doJSON(ctx, http.MethodGet, "/deepresearch/tasks/"+url.PathEscape(taskID)+"/status", nil, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Mode == "" && resp.ResearchMode != "" {
		resp.Mode = resp.ResearchMode
	}
	return &resp, nil
}

// DeepResearchWait polls DeepResearchStatus until completed, failed, or cancelled.
func (c *Client) DeepResearchWait(ctx context.Context, taskID string, pollInterval time.Duration) (*DeepResearchStatusResponse, error) {
	if pollInterval <= 0 {
		pollInterval = 5 * time.Second
	}
	for {
		st, err := c.DeepResearchStatus(ctx, taskID)
		if err != nil {
			return nil, err
		}
		switch st.Status {
		case "completed":
			return st, nil
		case "failed":
			msg := st.Error
			if msg == "" {
				msg = "deepresearch task failed"
			}
			return st, fmt.Errorf("valyu: %s", msg)
		case "cancelled":
			return st, fmt.Errorf("valyu: deepresearch task cancelled")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}

// DeepResearchList lists recent DeepResearch tasks (GET /v1/deepresearch/list).
func (c *Client) DeepResearchList(ctx context.Context, limit int) (*DeepResearchListResponse, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var resp DeepResearchListResponse
	if err := c.doJSON(ctx, http.MethodGet, "/deepresearch/list", q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeepResearchUpdate sends a follow-up instruction to a running task.
func (c *Client) DeepResearchUpdate(ctx context.Context, taskID, instruction string) (*DeepResearchOperationResponse, error) {
	var resp DeepResearchOperationResponse
	body := map[string]string{"instruction": instruction}
	if err := c.doJSON(ctx, http.MethodPost, "/deepresearch/tasks/"+url.PathEscape(taskID)+"/update", nil, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeepResearchCancel cancels a running task.
func (c *Client) DeepResearchCancel(ctx context.Context, taskID string) (*DeepResearchOperationResponse, error) {
	var resp DeepResearchOperationResponse
	if err := c.doJSON(ctx, http.MethodPost, "/deepresearch/tasks/"+url.PathEscape(taskID)+"/cancel", nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeepResearchDelete deletes a finished task.
func (c *Client) DeepResearchDelete(ctx context.Context, taskID string) (*DeepResearchOperationResponse, error) {
	var resp DeepResearchOperationResponse
	if err := c.doJSON(ctx, http.MethodDelete, "/deepresearch/tasks/"+url.PathEscape(taskID)+"/delete", nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeepResearchTogglePublic toggles public visibility of a task.
func (c *Client) DeepResearchTogglePublic(ctx context.Context, taskID string, isPublic bool) (*DeepResearchOperationResponse, error) {
	var resp DeepResearchOperationResponse
	body := map[string]bool{"public": isPublic}
	if err := c.doJSON(ctx, http.MethodPost, "/deepresearch/tasks/"+url.PathEscape(taskID)+"/public", nil, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeepResearchRespond answers a HITL checkpoint on a paused task.
func (c *Client) DeepResearchRespond(ctx context.Context, taskID, interactionID string, response map[string]any) (*DeepResearchOperationResponse, error) {
	var resp DeepResearchOperationResponse
	body := map[string]any{
		"interaction_id": interactionID,
		"response":       response,
	}
	if err := c.doJSON(ctx, http.MethodPost, "/deepresearch/tasks/"+url.PathEscape(taskID)+"/respond", nil, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeepResearchGetAssets downloads a binary asset (image, deliverable, PDF).
// When token is non-empty, authenticates with ?token=... instead of x-api-key.
func (c *Client) DeepResearchGetAssets(ctx context.Context, taskID, assetID, token string) (*DeepResearchAsset, error) {
	q := url.Values{}
	if token != "" {
		q.Set("token", token)
	}
	path := "/deepresearch/tasks/" + url.PathEscape(taskID) + "/assets/" + url.PathEscape(assetID)
	status, hdrs, raw, err := c.doRaw(ctx, http.MethodGet, path, q, nil, token == "")
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, parseAPIError(status, hdrs, raw)
	}
	ct := hdrs.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	return &DeepResearchAsset{Data: raw, ContentType: ct}, nil
}
