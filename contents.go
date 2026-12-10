package valyu

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// ContentsRequest configures POST /v1/contents.
type ContentsRequest struct {
	URLs                  []string `json:"urls"`
	Summary               any      `json:"summary,omitempty"`
	ExtractEffort         string   `json:"extract_effort,omitempty"`
	ResponseLength        any      `json:"response_length,omitempty"`
	MaxPriceDollars       *float64 `json:"max_price_dollars,omitempty"`
	Screenshot            *bool    `json:"screenshot,omitempty"`
	Async                 *bool    `json:"async,omitempty"`
	WebhookURL            string   `json:"webhook_url,omitempty"`
	StartDate             string   `json:"start_date,omitempty"`
	EndDate               string   `json:"end_date,omitempty"`
	HistoricalCache       *bool    `json:"historical_cache,omitempty"`
	HistoricalCacheStrict string   `json:"historical_cache_strict,omitempty"`
	IncludeImageLinks     *bool    `json:"include_image_links,omitempty"`
	MaxAge                *int     `json:"max_age,omitempty"`
}

// ContentResult is one extracted URL result.
type ContentResult struct {
	URL             string            `json:"url"`
	Status          string            `json:"status,omitempty"`
	Error           string            `json:"error,omitempty"`
	Title           string            `json:"title,omitempty"`
	Content         json.RawMessage   `json:"content,omitempty"`
	Length          int64             `json:"length,omitempty"`
	Source          string            `json:"source,omitempty"`
	Price           *float64          `json:"price,omitempty"`
	Description     string            `json:"description,omitempty"`
	Summary         json.RawMessage   `json:"summary,omitempty"`
	SummarySuccess  *bool             `json:"summary_success,omitempty"`
	DataType        string            `json:"data_type,omitempty"`
	ImageURL        map[string]string `json:"image_url,omitempty"`
	ScreenshotURL   string            `json:"screenshot_url,omitempty"`
	SourceType      string            `json:"source_type,omitempty"`
	PublicationDate string            `json:"publication_date,omitempty"`
	Citation        string            `json:"citation,omitempty"`
	CacheState      string            `json:"cache_state,omitempty"`
	CrawledAt       string            `json:"crawled_at,omitempty"`
	HTTPStatus      *int              `json:"http_status,omitempty"`
	FinalURL        string            `json:"final_url,omitempty"`
}

// ContentsResponse is returned by synchronous POST /v1/contents.
type ContentsResponse struct {
	Success          bool            `json:"success"`
	Error            string          `json:"error,omitempty"`
	TxID             string          `json:"tx_id,omitempty"`
	URLsRequested    int             `json:"urls_requested,omitempty"`
	URLsProcessed    int             `json:"urls_processed,omitempty"`
	URLsFailed       int             `json:"urls_failed,omitempty"`
	Results          []ContentResult `json:"results,omitempty"`
	TotalCostDollars float64         `json:"total_cost_dollars,omitempty"`
	TotalCharacters  int64           `json:"total_characters,omitempty"`
	IsProvisioning   bool            `json:"isProvisioning,omitempty"`
}

// ContentsAsyncJobResponse is returned by POST /v1/contents with async=true (HTTP 202).
type ContentsAsyncJobResponse struct {
	JobID         string `json:"jobId"`
	Status        string `json:"status"`
	URLsTotal     int    `json:"urlsTotal"`
	PollURL       string `json:"pollUrl,omitempty"`
	WebhookSecret string `json:"webhookSecret,omitempty"`
	TxID          string `json:"txId,omitempty"`
}

// ContentsJobResponse is returned by GET /v1/contents/jobs/{job_id}.
type ContentsJobResponse struct {
	JobID             string          `json:"jobId"`
	Status            string          `json:"status"`
	URLsTotal         int             `json:"urlsTotal"`
	URLsProcessed     int             `json:"urlsProcessed"`
	URLsFailed        int             `json:"urlsFailed"`
	CreatedAt         int64           `json:"createdAt"`
	UpdatedAt         int64           `json:"updatedAt"`
	CurrentBatch      *int            `json:"currentBatch,omitempty"`
	TotalBatches      *int            `json:"totalBatches,omitempty"`
	Results           []ContentResult `json:"results,omitempty"`
	ActualCostDollars *float64        `json:"actualCostDollars,omitempty"`
	Error             string          `json:"error,omitempty"`
	WebhookSecret     string          `json:"webhookSecret,omitempty"`
}

// Contents executes synchronous POST /v1/contents.
func (c *Client) Contents(ctx context.Context, req *ContentsRequest) (*ContentsResponse, error) {
	var resp ContentsResponse
	if err := c.doJSON(ctx, http.MethodPost, "/contents", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ContentsAsync starts an asynchronous Contents job (POST /v1/contents with async=true).
func (c *Client) ContentsAsync(ctx context.Context, req *ContentsRequest) (*ContentsAsyncJobResponse, error) {
	cp := *req
	t := true
	cp.Async = &t
	var resp ContentsAsyncJobResponse
	if err := c.doJSON(ctx, http.MethodPost, "/contents", nil, &cp, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetContentsJob fetches status and results for an async Contents job.
func (c *Client) GetContentsJob(ctx context.Context, jobID string) (*ContentsJobResponse, error) {
	var resp ContentsJobResponse
	if err := c.doJSON(ctx, http.MethodGet, "/contents/jobs/"+url.PathEscape(jobID), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// WaitForContentsJob polls GetContentsJob until status is completed, partial, or failed.
func (c *Client) WaitForContentsJob(
	ctx context.Context,
	jobID string,
	pollInterval time.Duration,
) (*ContentsJobResponse, error) {
	if pollInterval <= 0 {
		pollInterval = 5 * time.Second
	}
	for {
		job, err := c.GetContentsJob(ctx, jobID)
		if err != nil {
			return nil, err
		}
		switch job.Status {
		case "completed", "partial":
			return job, nil
		case "failed":
			msg := job.Error
			if msg == "" {
				msg = "contents job failed"
			}
			return job, fmt.Errorf("valyu: %s", msg)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}
