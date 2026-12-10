package valyu

import (
	"context"
	"encoding/json"
	"net/http"
)

// AnswerRequest configures POST /v1/answer.
type AnswerRequest struct {
	Query              string         `json:"query"`
	StructuredOutput   map[string]any `json:"structured_output,omitempty"`
	SystemInstructions string         `json:"system_instructions,omitempty"`
	SearchType         string         `json:"search_type,omitempty"`
	DataMaxPrice       *float64       `json:"data_max_price,omitempty"`
	CountryCode        string         `json:"country_code,omitempty"`
	IncludedSources    []string       `json:"included_sources,omitempty"`
	ExcludedSources    []string       `json:"excluded_sources,omitempty"`
	StartDate          string         `json:"start_date,omitempty"`
	EndDate            string         `json:"end_date,omitempty"`
	FastMode           *bool          `json:"fast_mode,omitempty"`
}

// AnswerResponse is returned by POST /v1/answer.
type AnswerResponse struct {
	Success            bool              `json:"success"`
	Error              string            `json:"error,omitempty"`
	TxID               string            `json:"tx_id,omitempty"`
	OriginalQuery      string            `json:"original_query,omitempty"`
	Contents           json.RawMessage   `json:"contents,omitempty"`
	SearchResults      []SearchResult    `json:"search_results,omitempty"`
	SearchMetadata     map[string]any    `json:"search_metadata,omitempty"`
	AIUsage            map[string]any    `json:"ai_usage,omitempty"`
	Cost               map[string]any    `json:"cost,omitempty"`
	ExtractionMetadata map[string]any    `json:"extraction_metadata,omitempty"`
	Warnings           []ResponseWarning `json:"warnings,omitempty"`
}

// Answer executes POST /v1/answer.
//
// Deprecated: POST /v1/answer sunsets on 17 December 2026. Use DeepResearchCreate
// with Mode "instant" for quick cited answers, or Search with your own model.
func (c *Client) Answer(ctx context.Context, req *AnswerRequest) (*AnswerResponse, error) {
	var resp AnswerResponse
	if err := c.doJSON(ctx, http.MethodPost, "/answer", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
