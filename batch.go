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

// BatchCounts holds task status counts for a batch.
type BatchCounts struct {
	Total     int `json:"total"`
	Queued    int `json:"queued"`
	Running   int `json:"running"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Cancelled int `json:"cancelled"`
}

// DeepResearchBatch represents a batch of DeepResearch tasks.
type DeepResearchBatch struct {
	BatchID        string                    `json:"batch_id"`
	OrganisationID string                    `json:"organisation_id,omitempty"`
	Status         string                    `json:"status"`
	Mode           string                    `json:"mode,omitempty"`
	Name           string                    `json:"name,omitempty"`
	OutputFormats  []any                     `json:"output_formats,omitempty"`
	SearchParams   *DeepResearchSearchConfig `json:"search_params,omitempty"`
	CreatedAt      string                    `json:"created_at,omitempty"`
	CompletedAt    string                    `json:"completed_at,omitempty"`
	Counts         *BatchCounts              `json:"counts,omitempty"`
	Cost           float64                   `json:"cost,omitempty"`
	WebhookSecret  string                    `json:"webhook_secret,omitempty"`
	Metadata       map[string]any            `json:"metadata,omitempty"`
}

// CreateBatchRequest configures POST /v1/deepresearch/batches.
type CreateBatchRequest struct {
	Name          string                    `json:"name,omitempty"`
	Mode          string                    `json:"mode,omitempty"`
	OutputFormats []any                     `json:"output_formats,omitempty"`
	Search        *DeepResearchSearchConfig `json:"search,omitempty"`
	WebhookURL    string                    `json:"webhook_url,omitempty"`
	Metadata      map[string]any            `json:"metadata,omitempty"`
}

// BatchTaskInput is one task passed to BatchAddTasks.
type BatchTaskInput struct {
	ID               string         `json:"id,omitempty"`
	Query            string         `json:"query"`
	ResearchStrategy string         `json:"research_strategy,omitempty"`
	ReportFormat     string         `json:"report_format,omitempty"`
	URLs             []string       `json:"urls,omitempty"`
	Metadata         map[string]any `json:"metadata,omitempty"`
}

// AddBatchTasksResponse is returned by POST /v1/deepresearch/batches/{id}/tasks.
type AddBatchTasksResponse struct {
	BatchID string `json:"batch_id"`
	Added   int    `json:"added"`
	Tasks   []struct {
		TaskID         string `json:"task_id,omitempty"`
		DeepResearchID string `json:"deepresearch_id"`
		Status         string `json:"status"`
	} `json:"tasks,omitempty"`
	Counts  *BatchCounts `json:"counts,omitempty"`
	Message string       `json:"message,omitempty"`
}

// ListBatchTasksOptions filters GET /v1/deepresearch/batches/{id}/tasks.
type ListBatchTasksOptions struct {
	Status        string
	Limit         int
	LastKey       string
	IncludeOutput bool
}

// BatchTaskListItem is one task in ListBatchTasksResponse.
type BatchTaskListItem struct {
	DeepResearchID string          `json:"deepresearch_id"`
	TaskID         string          `json:"task_id,omitempty"`
	Query          string          `json:"query"`
	Status         string          `json:"status"`
	CreatedAt      string          `json:"created_at"`
	CompletedAt    string          `json:"completed_at,omitempty"`
	OutputType     string          `json:"output_type,omitempty"`
	Output         json.RawMessage `json:"output,omitempty"`
	PDFURL         string          `json:"pdf_url,omitempty"`
	Error          string          `json:"error,omitempty"`
	Cost           *float64        `json:"cost,omitempty"`
}

// ListBatchTasksResponse is returned by GET /v1/deepresearch/batches/{id}/tasks.
type ListBatchTasksResponse struct {
	BatchID    string              `json:"batch_id"`
	Tasks      []BatchTaskListItem `json:"tasks"`
	Pagination *struct {
		Count   int    `json:"count"`
		LastKey string `json:"last_key,omitempty"`
		HasMore bool   `json:"has_more"`
	} `json:"pagination,omitempty"`
}

// CancelBatchResponse is returned by POST /v1/deepresearch/batches/{id}/cancel.
type CancelBatchResponse struct {
	BatchID        string `json:"batch_id"`
	Status         string `json:"status"`
	CancelledCount int    `json:"cancelled_count"`
	Message        string `json:"message,omitempty"`
}

// BatchCreate creates a new DeepResearch batch.
func (c *Client) BatchCreate(ctx context.Context, req *CreateBatchRequest) (*DeepResearchBatch, error) {
	var resp DeepResearchBatch
	if err := c.doJSON(ctx, http.MethodPost, "/deepresearch/batches", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BatchStatus fetches a batch's current status and counts.
func (c *Client) BatchStatus(ctx context.Context, batchID string) (*DeepResearchBatch, error) {
	var wrapper struct {
		Batch *DeepResearchBatch `json:"batch"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/deepresearch/batches/"+url.PathEscape(batchID), nil, nil, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Batch == nil {
		return nil, fmt.Errorf("valyu: missing batch object in status response")
	}
	return wrapper.Batch, nil
}

// BatchAddTasks appends tasks to an open batch.
func (c *Client) BatchAddTasks(ctx context.Context, batchID string, tasks []BatchTaskInput) (*AddBatchTasksResponse, error) {
	var resp AddBatchTasksResponse
	body := map[string]any{"tasks": tasks}
	if err := c.doJSON(ctx, http.MethodPost, "/deepresearch/batches/"+url.PathEscape(batchID)+"/tasks", nil, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BatchListTasks lists tasks belonging to a batch.
func (c *Client) BatchListTasks(ctx context.Context, batchID string, opts *ListBatchTasksOptions) (*ListBatchTasksResponse, error) {
	q := url.Values{}
	if opts != nil {
		if opts.Status != "" {
			q.Set("status", opts.Status)
		}
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.LastKey != "" {
			q.Set("last_key", opts.LastKey)
		}
		if opts.IncludeOutput {
			q.Set("include_output", "true")
		}
	}
	var resp ListBatchTasksResponse
	if err := c.doJSON(ctx, http.MethodGet, "/deepresearch/batches/"+url.PathEscape(batchID)+"/tasks", q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BatchCancel cancels a batch.
func (c *Client) BatchCancel(ctx context.Context, batchID string) (*CancelBatchResponse, error) {
	var resp CancelBatchResponse
	if err := c.doJSON(ctx, http.MethodPost, "/deepresearch/batches/"+url.PathEscape(batchID)+"/cancel", nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BatchList lists batches (GET /v1/deepresearch/batches).
func (c *Client) BatchList(ctx context.Context, limit int) ([]DeepResearchBatch, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var resp struct {
		Batches []DeepResearchBatch `json:"batches"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/deepresearch/batches", q, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Batches, nil
}

// BatchWait polls BatchStatus until completed, completed_with_errors, or cancelled.
func (c *Client) BatchWait(ctx context.Context, batchID string, pollInterval time.Duration) (*DeepResearchBatch, error) {
	if pollInterval <= 0 {
		pollInterval = 10 * time.Second
	}
	for {
		b, err := c.BatchStatus(ctx, batchID)
		if err != nil {
			return nil, err
		}
		switch b.Status {
		case "completed", "completed_with_errors", "cancelled":
			return b, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}
