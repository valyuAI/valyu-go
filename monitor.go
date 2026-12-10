package valyu

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// MonitorDigest batches a monitor's matches into one delivery per run. It is the `digest` object
// on create, update and the returned Monitor. A nil or null digest delivers each match as it happens.
//
// On create, Value(MonitorDigest{}) is a daily digest at 09:00 UTC. On update, the keys you set merge
// into the stored schedule. Empty fields are left out of the request.
type MonitorDigest struct {
	// Every is "day" (default), "week" or "month".
	Every string `json:"every,omitempty"`
	// At is the hour on the 24-hour clock, "HH:00" (default "09:00").
	At string `json:"at,omitempty"`
	// Timezone is an IANA name (default "UTC").
	Timezone string `json:"timezone,omitempty"`
	// Days picks the run days: 1 (Monday) to 7 (Sunday) for "week", 1 to 28 for "month"
	// (default [1] for both). Leave it nil for "day".
	Days []int `json:"days,omitempty"`
	// NextRunAt is when the digest next runs (UTC, ISO 8601). Set by the API on responses only.
	NextRunAt *string `json:"next_run_at,omitempty"`
}

// MonitorDeepResearchOptions turns DeepResearch on for a monitor: the `deep_research` object on
// create and update. Value(MonitorDeepResearchOptions{}) turns research on with defaults, and
// Null[MonitorDeepResearchOptions]() turns it off. Without a digest each match gets its own report;
// with a digest each digest run gets one report. Empty fields are left out of the request, and on
// update the keys you set merge into the stored settings (Settings is replaced whole).
type MonitorDeepResearchOptions struct {
	// Mode is "instant", "fast", "standard" (default), "heavy" or "max".
	Mode string
	// Query is a custom research brief; Null[string]() clears it.
	Query Nullable[string]
	// Settings holds extra DeepResearch task fields.
	Settings map[string]any
}

func (o MonitorDeepResearchOptions) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	if o.Mode != "" {
		m["mode"] = o.Mode
	}
	if o.Query.Set {
		m["query"] = o.Query
	}
	if o.Settings != nil {
		m["settings"] = o.Settings
	}
	return json.Marshal(m)
}

// MonitorExtract configures JSON output extraction (`extract`) on a monitor.
type MonitorExtract struct {
	Schema map[string]any `json:"schema"`
}

// MonitorCreateRequest configures POST /v1/monitor.
//
// Academic sources supported: arxiv, pubmed, biorxiv, medrxiv, chemrxiv,
// clinicaltrials, patents_us, patents_eu (and legacy patents).
//
// Digest and DeepResearch are independent and off when unset: each match is
// delivered as it happens, with no research. Value(MonitorDigest{}) batches
// matches into a daily digest at 09:00 UTC; Value(MonitorDeepResearchOptions{})
// turns research on with defaults.
type MonitorCreateRequest struct {
	Query           string
	Name            Nullable[string]
	Sources         Nullable[[]string]
	Active          *bool
	WebhookURL      Nullable[string]
	PauseAt         Nullable[string]
	EmailAlerts     *bool
	EmailRecipients Nullable[[]string]
	Digest          Nullable[MonitorDigest]
	DeepResearch    Nullable[MonitorDeepResearchOptions]
	Extract         Nullable[MonitorExtract]
}

func (r MonitorCreateRequest) MarshalJSON() ([]byte, error) {
	m := map[string]any{"query": r.Query}
	if r.Name.Set {
		m["name"] = r.Name
	}
	if r.Sources.Set {
		m["sources"] = r.Sources
	}
	if r.Active != nil {
		m["active"] = *r.Active
	}
	if r.WebhookURL.Set {
		m["webhook_url"] = r.WebhookURL
	}
	if r.PauseAt.Set {
		m["pause_at"] = r.PauseAt
	}
	if r.EmailAlerts != nil {
		m["email_alerts"] = *r.EmailAlerts
	}
	if r.EmailRecipients.Set {
		m["email_recipients"] = r.EmailRecipients
	}
	if r.Digest.Set {
		m["digest"] = r.Digest
	}
	if r.DeepResearch.Set {
		m["deep_research"] = r.DeepResearch
	}
	if r.Extract.Set {
		m["extract"] = r.Extract
	}
	return json.Marshal(m)
}

// MonitorUpdateRequest configures PATCH /v1/monitor/{id}.
// Only fields explicitly set are serialized; use Null[T]() to clear nullable fields.
// Digest: Null[MonitorDigest]() delivers each match as it happens again, and
// DeepResearch: Null[MonitorDeepResearchOptions]() turns research off (the stored
// mode, query and settings come back when it is turned on again).
type MonitorUpdateRequest struct {
	Query           *string
	Name            Nullable[string]
	Sources         Nullable[[]string]
	Active          *bool
	WebhookURL      Nullable[string]
	PauseAt         Nullable[string]
	EmailAlerts     *bool
	EmailRecipients Nullable[[]string]
	Digest          Nullable[MonitorDigest]
	DeepResearch    Nullable[MonitorDeepResearchOptions]
	Extract         Nullable[MonitorExtract]
}

func (r MonitorUpdateRequest) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	if r.Query != nil {
		m["query"] = *r.Query
	}
	if r.Name.Set {
		m["name"] = r.Name
	}
	if r.Sources.Set {
		m["sources"] = r.Sources
	}
	if r.Active != nil {
		m["active"] = *r.Active
	}
	if r.WebhookURL.Set {
		m["webhook_url"] = r.WebhookURL
	}
	if r.PauseAt.Set {
		m["pause_at"] = r.PauseAt
	}
	if r.EmailAlerts != nil {
		m["email_alerts"] = *r.EmailAlerts
	}
	if r.EmailRecipients.Set {
		m["email_recipients"] = r.EmailRecipients
	}
	if r.Digest.Set {
		m["digest"] = r.Digest
	}
	if r.DeepResearch.Set {
		m["deep_research"] = r.DeepResearch
	}
	if r.Extract.Set {
		m["extract"] = r.Extract
	}
	return json.Marshal(m)
}

// MonitorDeepResearch is the research a returned Monitor runs. Monitor.DeepResearch is nil when
// research is off.
type MonitorDeepResearch struct {
	Mode     string         `json:"mode"`
	Query    *string        `json:"query"`
	Settings map[string]any `json:"settings"`
}

// Monitor represents a standing monitor returned by the Monitor API.
type Monitor struct {
	ID      string   `json:"id"`
	Name    *string  `json:"name"`
	Query   string   `json:"query"`
	Sources []string `json:"sources,omitempty"`
	Active  bool     `json:"active"`
	// PausedReason says why the system paused the monitor: MonitorPausedSpendCapReached when the
	// key that created it reached its spend cap, MonitorPausedInsufficientCredits when the
	// organisation's balance cannot pay, MonitorPausedSubscriptionRequired from 1 January 2027 when
	// the organisation has no subscription plan. It is nil while active and when you paused it
	// yourself (MonitorPause or PauseAt). Compare it as a string: the API may add reasons.
	PausedReason    *string  `json:"paused_reason"`
	WebhookURL      *string  `json:"webhook_url"`
	PauseAt         *string  `json:"pause_at,omitempty"`
	EmailAlerts     *bool    `json:"email_alerts,omitempty"`
	EmailRecipients []string `json:"email_recipients,omitempty"`
	// Digest is the batching schedule; nil when each match is delivered as it happens.
	Digest *MonitorDigest `json:"digest"`
	// DeepResearch is the research each match (or digest run) starts; nil when research is off.
	DeepResearch  *MonitorDeepResearch `json:"deep_research"`
	Extract       *MonitorExtract      `json:"extract,omitempty"`
	Pricing       *MonitorPricing      `json:"pricing,omitempty"`
	WebhookSecret string               `json:"webhook_secret,omitempty"`
	CreatedAt     string               `json:"created_at"`
	UpdatedAt     string               `json:"updated_at"`
	// Raw is the JSON the API returned, so fields this SDK version does not name yet stay readable.
	Raw json.RawMessage `json:"-"`
}

// Values of Monitor.PausedReason. MonitorCreate and MonitorResume return the same codes as a
// *ProblemError: 402 for the first two when the key or organisation cannot pay today's charge,
// and 403 for MonitorPausedSubscriptionRequired (from 1 January 2027) with Recovery["upgrade_url"].
const (
	MonitorPausedSpendCapReached      = "spend_cap_reached"
	MonitorPausedInsufficientCredits  = "insufficient_credits"
	MonitorPausedSubscriptionRequired = "subscription_required"
)

// MonitorPricing is what an active monitor is charged per UTC day for the sources it
// watches. JSON output is charged on top, per match.
type MonitorPricing struct {
	DailyCredits int `json:"daily_credits"`
}

// MonitorListOptions filters GET /v1/monitor.
type MonitorListOptions struct {
	Limit  int
	Offset int
}

// MonitorListResponse is returned by GET /v1/monitor.
type MonitorListResponse struct {
	Monitors []Monitor `json:"monitors"`
	HasMore  bool      `json:"has_more"`
}

// MonitorDeleteResponse is returned by DELETE /v1/monitor/{id}.
type MonitorDeleteResponse struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// MonitorWebhookTestResponse is returned by POST /v1/monitor/{id}/webhook/test.
type MonitorWebhookTestResponse struct {
	Delivered bool `json:"delivered"`
	// ReceiverStatusCode is the HTTP status your endpoint answered with; nil when it was not reached.
	ReceiverStatusCode *int `json:"status_code"`
	// ReceiverError describes why delivery to your endpoint failed; nil on success.
	ReceiverError *string `json:"error"`
}

// MonitorAlertItem describes the matched document on a MonitorAlert.
type MonitorAlertItem struct {
	Title       *string  `json:"title"`
	URL         *string  `json:"url"`
	Authors     []string `json:"authors"`
	PublishedAt *string  `json:"published_at"`
	DOI         *string  `json:"doi"`
	Source      *string  `json:"source"`
	Categories  []string `json:"categories"`
	Journal     *string  `json:"journal"`
	// Raw is the JSON the API returned, so fields this SDK version does not name yet stay readable.
	Raw json.RawMessage `json:"-"`
}

// MonitorClinicalTrialChange is one tracked field that changed since the trial's
// previous registry revision.
type MonitorClinicalTrialChange struct {
	Field string          `json:"field"`
	From  json.RawMessage `json:"from"`
	To    json.RawMessage `json:"to"`
}

// MonitorClinicalTrial holds the structured facts of a clinicaltrials alert. One
// alert is one registry revision (a new registration or an update), so a study
// can alert more than once.
type MonitorClinicalTrial struct {
	NCTID                 *string  `json:"nct_id"`
	IsNew                 *bool    `json:"is_new"`
	OverallStatus         *string  `json:"overall_status"`
	Phases                []string `json:"phases"`
	StudyType             *string  `json:"study_type"`
	Enrollment            *int     `json:"enrollment"`
	Sponsor               *string  `json:"sponsor"`
	FirstPostDate         *string  `json:"first_post_date"`
	PrimaryCompletionDate *string  `json:"primary_completion_date"`
	CompletionDate        *string  `json:"completion_date"`
	ResultsFirstPostDate  *string  `json:"results_first_post_date"`
	HasResults            *bool    `json:"has_results"`
	// Changes is what changed since the previous revision: empty for a new
	// registration or routine edit, nil when no earlier revision was stored yet.
	Changes []MonitorClinicalTrialChange `json:"changes"`
}

// MonitorPatent holds the structured facts of a patents_us or patents_eu alert.
type MonitorPatent struct {
	PatentUID    *string `json:"patent_uid"` // "US:<number>" or "EP:<number>"
	PatentNumber *string `json:"patent_number"`
	KindCode     *string `json:"kind_code"` // B1/B2 a grant, A1/A2 an application
	Assignee     *string `json:"assignee"`
	FilingDate   *string `json:"filing_date"`
	IPC          *string `json:"ipc"`
}

// MonitorFeedback is feedback recorded on a monitor alert.
type MonitorFeedback struct {
	AlertID   string  `json:"alert_id"`
	ItemTitle *string `json:"item_title"`
	IsMatch   bool    `json:"is_match"`
	Feedback  string  `json:"feedback"`
	CreatedAt string  `json:"created_at"`
}

// MonitorAlert is an alert generated when a newly processed item matched a monitor.
type MonitorAlert struct {
	ID             string           `json:"id"`
	MonitorID      *string          `json:"monitor_id"`
	MonitorName    *string          `json:"monitor_name"`
	Query          string           `json:"query"`
	StoryID        *string          `json:"story_id"`
	Item           MonitorAlertItem `json:"item"`
	Score          *float64         `json:"score"`
	Status         string           `json:"status"`
	StatusReason   *string          `json:"status_reason"`
	DeepResearchID *string          `json:"deepresearch_id"`
	Extracted      json.RawMessage  `json:"extracted,omitempty"`
	// ClinicalTrial is set on clinicaltrials alerts only.
	ClinicalTrial *MonitorClinicalTrial `json:"clinical_trial,omitempty"`
	// Patent is set on patents_us and patents_eu alerts only.
	Patent    *MonitorPatent   `json:"patent,omitempty"`
	MatchedAt string           `json:"matched_at"`
	StartedAt *string          `json:"started_at"`
	Feedback  *MonitorFeedback `json:"feedback,omitempty"`
	// Raw is the JSON the API returned, so fields this SDK version does not name yet stay readable.
	Raw json.RawMessage `json:"-"`
}

// MonitorAlertsListOptions filters GET /v1/monitor/alerts.
type MonitorAlertsListOptions struct {
	MonitorID string
	Status    string
	Since     string
	Until     string
	Limit     int
	Offset    int
}

// MonitorAlertsListResponse is returned by GET /v1/monitor/alerts.
type MonitorAlertsListResponse struct {
	Alerts  []MonitorAlert `json:"alerts"`
	HasMore bool           `json:"has_more"`
}

// MonitorFeedbackRequest configures POST /v1/monitor/alerts/{id}/feedback.
type MonitorFeedbackRequest struct {
	IsMatch  bool             `json:"is_match"`
	Feedback Nullable[string] `json:"feedback,omitempty"`
}

func (r MonitorFeedbackRequest) MarshalJSON() ([]byte, error) {
	m := map[string]any{"is_match": r.IsMatch}
	if r.Feedback.Set {
		m["feedback"] = r.Feedback
	}
	return json.Marshal(m)
}

// MonitorFeedbackDeleteResponse is returned by DELETE /v1/monitor/alerts/{id}/feedback.
type MonitorFeedbackDeleteResponse struct {
	AlertID string `json:"alert_id"`
	Deleted bool   `json:"deleted"`
}

// MonitorFeedbackListResponse is returned by GET /v1/monitor/{id}/feedback.
type MonitorFeedbackListResponse struct {
	Feedback []MonitorFeedback `json:"feedback"`
	HasMore  bool              `json:"has_more"`
}

// MonitorCreate creates a monitor (POST /v1/monitor). Any API key can create one, including a key
// with a spend cap: the monitor's charges count against the cap of the key that created it.
func (c *Client) MonitorCreate(ctx context.Context, req *MonitorCreateRequest) (*Monitor, error) {
	var resp Monitor
	if err := c.doMonitorJSON(ctx, http.MethodPost, "/monitor", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorList lists monitors, newest first (GET /v1/monitor).
func (c *Client) MonitorList(ctx context.Context, opts *MonitorListOptions) (*MonitorListResponse, error) {
	q := url.Values{}
	if opts != nil {
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.Offset > 0 {
			q.Set("offset", strconv.Itoa(opts.Offset))
		}
	}
	var resp MonitorListResponse
	if err := c.doMonitorJSON(ctx, http.MethodGet, "/monitor", q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorGet reads a single monitor (GET /v1/monitor/{id}).
func (c *Client) MonitorGet(ctx context.Context, monitorID string) (*Monitor, error) {
	var resp Monitor
	if err := c.doMonitorJSON(ctx, http.MethodGet, "/monitor/"+url.PathEscape(monitorID), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorUpdate updates a monitor (PATCH /v1/monitor/{id}).
func (c *Client) MonitorUpdate(ctx context.Context, monitorID string, req *MonitorUpdateRequest) (*Monitor, error) {
	var resp Monitor
	if err := c.doMonitorJSON(ctx, http.MethodPatch, "/monitor/"+url.PathEscape(monitorID), nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorPause pauses a monitor (shorthand for MonitorUpdate with active=false).
func (c *Client) MonitorPause(ctx context.Context, monitorID string) (*Monitor, error) {
	active := false
	return c.MonitorUpdate(ctx, monitorID, &MonitorUpdateRequest{Active: &active})
}

// MonitorResume resumes a paused monitor (shorthand for MonitorUpdate with active=true). It returns
// a 402 *ProblemError with code MonitorPausedSpendCapReached or MonitorPausedInsufficientCredits
// when the creating key's spend cap or the organisation's balance cannot pay today's charge.
func (c *Client) MonitorResume(ctx context.Context, monitorID string) (*Monitor, error) {
	active := true
	return c.MonitorUpdate(ctx, monitorID, &MonitorUpdateRequest{Active: &active})
}

// MonitorDelete deletes a monitor (DELETE /v1/monitor/{id}).
func (c *Client) MonitorDelete(ctx context.Context, monitorID string) (*MonitorDeleteResponse, error) {
	var resp MonitorDeleteResponse
	if err := c.doMonitorJSON(ctx, http.MethodDelete, "/monitor/"+url.PathEscape(monitorID), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorTestWebhook sends a signed monitor.test event to the monitor's webhook.
func (c *Client) MonitorTestWebhook(ctx context.Context, monitorID string) (*MonitorWebhookTestResponse, error) {
	var resp MonitorWebhookTestResponse
	if err := c.doMonitorJSON(ctx, http.MethodPost, "/monitor/"+url.PathEscape(monitorID)+"/webhook/test", nil, map[string]any{}, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorRotateWebhookSecret rotates the monitor's webhook signing secret.
func (c *Client) MonitorRotateWebhookSecret(ctx context.Context, monitorID string) (*Monitor, error) {
	var resp Monitor
	if err := c.doMonitorJSON(ctx, http.MethodPost, "/monitor/"+url.PathEscape(monitorID)+"/webhook/rotate", nil, map[string]any{}, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorAlertsList lists matched alerts, newest first (GET /v1/monitor/alerts).
func (c *Client) MonitorAlertsList(ctx context.Context, opts *MonitorAlertsListOptions) (*MonitorAlertsListResponse, error) {
	q := url.Values{}
	if opts != nil {
		if opts.MonitorID != "" {
			q.Set("monitor_id", opts.MonitorID)
		}
		if opts.Status != "" {
			q.Set("status", opts.Status)
		}
		if opts.Since != "" {
			q.Set("since", opts.Since)
		}
		if opts.Until != "" {
			q.Set("until", opts.Until)
		}
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.Offset > 0 {
			q.Set("offset", strconv.Itoa(opts.Offset))
		}
	}
	var resp MonitorAlertsListResponse
	if err := c.doMonitorJSON(ctx, http.MethodGet, "/monitor/alerts", q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorAlertsGet reads a single alert (GET /v1/monitor/alerts/{id}).
func (c *Client) MonitorAlertsGet(ctx context.Context, alertID string) (*MonitorAlert, error) {
	var resp MonitorAlert
	if err := c.doMonitorJSON(ctx, http.MethodGet, "/monitor/alerts/"+url.PathEscape(alertID), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorFeedbackSubmit submits or replaces feedback on an alert.
func (c *Client) MonitorFeedbackSubmit(ctx context.Context, alertID string, req *MonitorFeedbackRequest) (*MonitorFeedback, error) {
	var resp MonitorFeedback
	if err := c.doMonitorJSON(ctx, http.MethodPost, "/monitor/alerts/"+url.PathEscape(alertID)+"/feedback", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorFeedbackGet reads feedback for an alert (returns nil, nil if none recorded).
func (c *Client) MonitorFeedbackGet(ctx context.Context, alertID string) (*MonitorFeedback, error) {
	var wrapper struct {
		Feedback *MonitorFeedback `json:"feedback"`
	}
	if err := c.doMonitorJSON(ctx, http.MethodGet, "/monitor/alerts/"+url.PathEscape(alertID)+"/feedback", nil, nil, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Feedback, nil
}

// MonitorFeedbackDelete deletes feedback for an alert.
func (c *Client) MonitorFeedbackDelete(ctx context.Context, alertID string) (*MonitorFeedbackDeleteResponse, error) {
	var resp MonitorFeedbackDeleteResponse
	if err := c.doMonitorJSON(ctx, http.MethodDelete, "/monitor/alerts/"+url.PathEscape(alertID)+"/feedback", nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MonitorFeedbackList lists feedback entries for a monitor, newest first.
func (c *Client) MonitorFeedbackList(ctx context.Context, monitorID string, limit int) (*MonitorFeedbackListResponse, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var resp MonitorFeedbackListResponse
	if err := c.doMonitorJSON(ctx, http.MethodGet, "/monitor/"+url.PathEscape(monitorID)+"/feedback", q, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UnmarshalJSON decodes a Monitor and keeps the raw JSON in Raw.
func (m *Monitor) UnmarshalJSON(b []byte) error {
	type plain Monitor
	if err := json.Unmarshal(b, (*plain)(m)); err != nil {
		return err
	}
	m.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// UnmarshalJSON decodes a MonitorAlertItem and keeps the raw JSON in Raw.
func (i *MonitorAlertItem) UnmarshalJSON(b []byte) error {
	type plain MonitorAlertItem
	if err := json.Unmarshal(b, (*plain)(i)); err != nil {
		return err
	}
	i.Raw = append(json.RawMessage(nil), b...)
	return nil
}

// UnmarshalJSON decodes a MonitorAlert and keeps the raw JSON in Raw.
func (a *MonitorAlert) UnmarshalJSON(b []byte) error {
	type plain MonitorAlert
	if err := json.Unmarshal(b, (*plain)(a)); err != nil {
		return err
	}
	if string(a.Extracted) == "null" {
		a.Extracted = nil
	}
	a.Raw = append(json.RawMessage(nil), b...)
	return nil
}
