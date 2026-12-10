// Package valyu provides the official Go SDK for the Valyu AI API.
//
// It covers Search, Contents (sync and async jobs), Answer, DeepResearch
// (including HITL checkpoints, deliverables, tools, and workflows), Batch,
// Datasources, Workflows, Monitor (academic sources + general monitor fields),
// automatic HTTP 429 retries, and webhook signature verification - using only
// the Go standard library.
package valyu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production Valyu API base URL.
	DefaultBaseURL = "https://api.valyu.ai/v1"
	// SDKVersion is reported in User-Agent and X-Valyu-SDK-Version headers.
	SDKVersion = "0.1.1"
	// DefaultMaxRateLimitRetries is the default number of automatic retries on HTTP 429.
	DefaultMaxRateLimitRetries = 2
	// maxRetryAfterSeconds caps how long a single 429 retry sleeps.
	maxRetryAfterSeconds = 60
)

// ErrMissingAPIKey is returned by NewFromEnv when VALYU_API_KEY is unset or empty.
var ErrMissingAPIKey = errors.New("valyu: VALYU_API_KEY environment variable is not set")

// ResponseWarning is a non-fatal notice returned by Search, Answer, or DeepResearch.
type ResponseWarning struct {
	Type    string         `json:"type"`
	Message string         `json:"message"`
	Detail  map[string]any `json:"detail,omitempty"`
}

// RateLimitEndpoint describes the bucket that hit a rate limit.
type RateLimitEndpoint struct {
	Endpoint          string  `json:"endpoint"`
	RequestsPerSecond float64 `json:"requests_per_second"`
}

// RateLimitDetail carries structured retry metadata from an HTTP 429 response.
type RateLimitDetail struct {
	RetryAfter int                `json:"retry_after"`
	Plan       string             `json:"plan,omitempty"`
	Limit      *RateLimitEndpoint `json:"limit,omitempty"`
	UpgradeURL string             `json:"upgrade_url,omitempty"`
	ContactURL string             `json:"contact_url,omitempty"`
}

// APIError is returned when a non-Monitor Valyu endpoint answers with a non-2xx status.
type APIError struct {
	StatusCode int
	Message    string
	Code       string
	RateLimit  *RateLimitDetail
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("valyu: HTTP %d (%s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("valyu: HTTP %d: %s", e.StatusCode, e.Message)
}

// FieldError is a single field-level validation error in an RFC 9457 ProblemError.
type FieldError struct {
	Field string `json:"field"`
	Error string `json:"error"`
}

// ProblemError is returned by the Monitor API for RFC 9457 problem responses.
type ProblemError struct {
	StatusCode  int              `json:"status"`
	Code        string           `json:"code,omitempty"`
	Detail      string           `json:"detail"`
	Hint        string           `json:"hint,omitempty"`
	Retryable   bool             `json:"retryable,omitempty"`
	RequestID   string           `json:"instance,omitempty"`
	FieldErrors []FieldError     `json:"field_errors,omitempty"`
	Recovery    map[string]any   `json:"recovery,omitempty"`
	RateLimit   *RateLimitDetail `json:"-"`
}

func (e *ProblemError) Error() string {
	msg := fmt.Sprintf("valyu monitor: HTTP %d: %s", e.StatusCode, e.Detail)
	if e.Code != "" {
		msg = fmt.Sprintf("valyu monitor: HTTP %d (%s): %s", e.StatusCode, e.Code, e.Detail)
	}
	if e.Hint != "" {
		if !strings.HasSuffix(e.Detail, ".") && !strings.HasSuffix(e.Detail, "!") && !strings.HasSuffix(e.Detail, "?") {
			msg += "."
		}
		msg += " " + e.Hint
	}
	return msg
}

// Nullable distinguishes between an omitted field, an explicit JSON null, and a set value.
// Use Value(v) to set a value and Null[T]() to send an explicit JSON null (e.g. to clear a field).
type Nullable[T any] struct {
	Set   bool
	Valid bool
	Val   T
}

// Value creates a Nullable holding a non-null value.
func Value[T any](v T) Nullable[T] {
	return Nullable[T]{Set: true, Valid: true, Val: v}
}

// Null creates a Nullable that marshals as explicit JSON null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{Set: true, Valid: false}
}

// MarshalJSON marshals either null or the underlying value.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if !n.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(n.Val)
}

// Client is a concurrency-safe client for the Valyu AI API.
type Client struct {
	apiKey              string
	baseURL             string
	httpClient          *http.Client
	maxRateLimitRetries int
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithBaseURL overrides the API base URL (useful for tests or a proxy).
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithHTTPClient sets a custom *http.Client.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithTimeout sets the timeout on the default *http.Client.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		c.httpClient.Timeout = d
	}
}

// WithMaxRateLimitRetries sets how many times HTTP 429 responses are retried (default 2; 0 disables).
func WithMaxRateLimitRetries(n int) ClientOption {
	return func(c *Client) {
		if n < 0 {
			n = 0
		}
		c.maxRateLimitRetries = n
	}
}

// New creates a new Valyu API client with the given API key.
func New(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		apiKey:              apiKey,
		baseURL:             DefaultBaseURL,
		httpClient:          &http.Client{Timeout: 120 * time.Second},
		maxRateLimitRetries: DefaultMaxRateLimitRetries,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// NewFromEnv creates a new Valyu client reading VALYU_API_KEY from the environment.
func NewFromEnv(opts ...ClientOption) (*Client, error) {
	key := strings.TrimSpace(os.Getenv("VALYU_API_KEY"))
	if key == "" {
		return nil, ErrMissingAPIKey
	}
	return New(key, opts...), nil
}

func (c *Client) doRaw(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body any,
	includeAPIKey bool,
) (int, http.Header, []byte, error) {
	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var encodedBody []byte
	if body != nil {
		var err error
		encodedBody, err = json.Marshal(body)
		if err != nil {
			return 0, nil, nil, fmt.Errorf("valyu: marshal request: %w", err)
		}
	}

	for attempt := 0; ; attempt++ {
		var reader io.Reader
		if encodedBody != nil {
			reader = bytes.NewReader(encodedBody)
		}
		req, err := http.NewRequestWithContext(ctx, method, fullURL, reader)
		if err != nil {
			return 0, nil, nil, fmt.Errorf("valyu: build request: %w", err)
		}
		if includeAPIKey {
			req.Header.Set("x-api-key", c.apiKey)
		}
		if encodedBody != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("User-Agent", "valyu-go/"+SDKVersion)
		req.Header.Set("X-Valyu-SDK", "valyu-go")
		req.Header.Set("X-Valyu-SDK-Version", SDKVersion)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return 0, nil, nil, err
		}
		respBytes, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return 0, nil, nil, readErr
		}

		if resp.StatusCode == http.StatusTooManyRequests && attempt < c.maxRateLimitRetries {
			wait := 1
			if rl := parseRateLimitDetail(resp.Header, respBytes); rl != nil {
				wait = rl.RetryAfter
			}
			if wait > maxRetryAfterSeconds {
				wait = maxRetryAfterSeconds
			}
			if wait > 0 {
				select {
				case <-ctx.Done():
					return 0, nil, nil, ctx.Err()
				case <-time.After(time.Duration(wait) * time.Second):
				}
			}
			continue
		}

		return resp.StatusCode, resp.Header, respBytes, nil
	}
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body any,
	out any,
) error {
	status, hdrs, raw, err := c.doRaw(ctx, method, path, query, body, true)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return parseAPIError(status, hdrs, raw)
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("valyu: decode response: %w", err)
	}
	return nil
}

func (c *Client) doMonitorJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	body any,
	out any,
) error {
	status, hdrs, raw, err := c.doRaw(ctx, method, path, query, body, true)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return parseProblemError(status, hdrs, raw)
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("valyu monitor: decode response: %w", err)
	}
	return nil
}

func parseAPIError(status int, hdrs http.Header, raw []byte) error {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)

	msg := firstString(m, "detail", "message", "error")
	if status == http.StatusTooManyRequests {
		if mMsg := firstString(m, "message", "error"); mMsg != "" {
			msg = mMsg
		}
	}
	if msg == "" {
		msg = strings.TrimSpace(string(raw))
	}
	if msg == "" {
		msg = http.StatusText(status)
	}
	var rl *RateLimitDetail
	if status == http.StatusTooManyRequests {
		rl = parseRateLimitDetail(hdrs, raw)
	}
	return &APIError{
		StatusCode: status,
		Message:    msg,
		Code:       firstString(m, "code"),
		RateLimit:  rl,
	}
}

func parseProblemError(status int, hdrs http.Header, raw []byte) error {
	p := &ProblemError{StatusCode: status}
	_ = json.Unmarshal(raw, p)
	p.StatusCode = status
	if p.Detail == "" {
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		p.Detail = firstString(m, "detail", "message", "error")
		if p.Detail == "" {
			p.Detail = strings.TrimSpace(string(raw))
		}
		if p.Detail == "" {
			p.Detail = http.StatusText(status)
		}
	}
	if p.RequestID == "" {
		p.RequestID = hdrs.Get("x-valyu-tx-id")
	}
	if status == http.StatusTooManyRequests {
		p.RateLimit = parseRateLimitDetail(hdrs, raw)
	}
	return p
}

func parseRateLimitDetail(hdrs http.Header, raw []byte) *RateLimitDetail {
	var m map[string]any
	_ = json.Unmarshal(raw, &m)

	retryAfter := -1
	if v, ok := m["retry_after"]; ok {
		if f, ok := v.(float64); ok && !math.IsNaN(f) {
			retryAfter = int(math.Ceil(f))
		}
	}
	if retryAfter < 0 {
		if h := strings.TrimSpace(hdrs.Get("Retry-After")); h != "" {
			if n, err := strconv.Atoi(h); err == nil {
				retryAfter = n
			}
		}
	}
	if retryAfter < 0 {
		return nil
	}

	rl := &RateLimitDetail{
		RetryAfter: retryAfter,
		Plan:       firstString(m, "plan"),
		UpgradeURL: firstString(m, "upgrade_url"),
		ContactURL: firstString(m, "contact_url"),
	}
	if lim, ok := m["limit"].(map[string]any); ok {
		ep := firstString(lim, "endpoint")
		rps, _ := lim["requests_per_second"].(float64)
		if ep != "" {
			rl.Limit = &RateLimitEndpoint{Endpoint: ep, RequestsPerSecond: rps}
		}
	}
	return rl
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}
