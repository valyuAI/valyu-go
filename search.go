package valyu

import (
	"context"
	"encoding/json"
	"net/http"
)

// SearchRequest configures POST /v1/search.
type SearchRequest struct {
	Query                 string             `json:"query"`
	SearchType            string             `json:"search_type,omitempty"`
	MaxNumResults         int                `json:"max_num_results,omitempty"`
	MaxPrice              *float64           `json:"max_price,omitempty"`
	IsToolCall            *bool              `json:"is_tool_call,omitempty"`
	RelevanceThreshold    *float64           `json:"relevance_threshold,omitempty"`
	IncludedSources       []string           `json:"included_sources,omitempty"`
	ExcludedSources       []string           `json:"excluded_sources,omitempty"`
	SourceBiases          map[string]float64 `json:"source_biases,omitempty"`
	Category              string             `json:"category,omitempty"`
	StartDate             string             `json:"start_date,omitempty"`
	EndDate               string             `json:"end_date,omitempty"`
	HistoricalCache       *bool              `json:"historical_cache,omitempty"`
	HistoricalCacheStrict string             `json:"historical_cache_strict,omitempty"`
	IncludeAbstracts      *bool              `json:"include_abstracts,omitempty"`
	IncludeImageLinks     *bool              `json:"include_image_links,omitempty"`
	CountryCode           string             `json:"country_code,omitempty"`
	ResponseLength        any                `json:"response_length,omitempty"`
	FastMode              *bool              `json:"fast_mode,omitempty"`
	URLOnly               *bool              `json:"url_only,omitempty"`
	Instructions          string             `json:"instructions,omitempty"`
}

// SearchResult is a single item returned by POST /v1/search.
type SearchResult struct {
	ID              string            `json:"id,omitempty"`
	Title           string            `json:"title,omitempty"`
	URL             string            `json:"url,omitempty"`
	Content         json.RawMessage   `json:"content,omitempty"`
	Description     string            `json:"description,omitempty"`
	Source          string            `json:"source,omitempty"`
	SourceType      string            `json:"source_type,omitempty"`
	DataType        string            `json:"data_type,omitempty"`
	Date            string            `json:"date,omitempty"`
	Length          int64             `json:"length,omitempty"`
	Price           float64           `json:"price,omitempty"`
	RelevanceScore  *float64          `json:"relevance_score,omitempty"`
	PublicationDate string            `json:"publication_date,omitempty"`
	ImageURL        map[string]string `json:"image_url,omitempty"`
	Abstract        string            `json:"abstract,omitempty"`
	DOI             string            `json:"doi,omitempty"`
	Citation        string            `json:"citation,omitempty"`
	CitationCount   *int              `json:"citation_count,omitempty"`
	Authors         []string          `json:"authors,omitempty"`
	References      string            `json:"references,omitempty"`
	Metadata        map[string]any    `json:"metadata,omitempty"`
}

// ResultsBySource counts results split across web and proprietary sources.
type ResultsBySource struct {
	Web         int `json:"web"`
	Proprietary int `json:"proprietary"`
}

// SearchResponse is returned by POST /v1/search.
type SearchResponse struct {
	Success               bool              `json:"success"`
	Error                 string            `json:"error,omitempty"`
	TxID                  string            `json:"tx_id,omitempty"`
	Query                 string            `json:"query,omitempty"`
	Results               []SearchResult    `json:"results,omitempty"`
	ResultsBySource       *ResultsBySource  `json:"results_by_source,omitempty"`
	TotalDeductionDollars float64           `json:"total_deduction_dollars,omitempty"`
	TotalCharacters       int64             `json:"total_characters,omitempty"`
	Warnings              []ResponseWarning `json:"warnings,omitempty"`
}

// FeedbackRequest is sent to POST /v1/feedback.
type FeedbackRequest struct {
	TxID      string `json:"tx_id"`
	Feedback  string `json:"feedback,omitempty"`
	Sentiment string `json:"sentiment,omitempty"` // "very good", "good", "bad", "very bad"
}

// FeedbackResponse is returned by POST /v1/feedback.
type FeedbackResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// Search executes POST /v1/search.
func (c *Client) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	var resp SearchResponse
	if err := c.doJSON(ctx, http.MethodPost, "/search", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SubmitFeedback sends search quality feedback to POST /v1/feedback.
func (c *Client) SubmitFeedback(ctx context.Context, req *FeedbackRequest) (*FeedbackResponse, error) {
	var resp FeedbackResponse
	if err := c.doJSON(ctx, http.MethodPost, "/feedback", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
