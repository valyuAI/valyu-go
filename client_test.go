package valyu

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func boolPtr(b bool) *bool { return &b }
func intPtr(i int) *int    { return &i }

func TestSearchHeadersAnd429Retry(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if r.URL.Path != "/search" || r.Method != http.MethodPost {
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "val_test" {
			t.Fatalf("missing x-api-key header")
		}
		if r.Header.Get("X-Valyu-SDK") != "valyu-go" {
			t.Fatalf("missing X-Valyu-SDK header")
		}
		if attempts == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate_limited","retry_after":0}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"tx_id":"tx_1","query":"CRISPR","results":[{"title":"Paper","url":"https://arxiv.org/abs/1","content":"text","abstract":"abs"}],"warnings":[{"type":"plan_skip","message":"skipped"}]}`))
	}))
	defer srv.Close()

	c := New("val_test", WithBaseURL(srv.URL))
	resp, err := c.Search(context.Background(), &SearchRequest{
		Query:                 "CRISPR",
		MaxNumResults:         5,
		HistoricalCache:       boolPtr(true),
		HistoricalCacheStrict: "only",
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts)
	}
	if resp.TxID != "tx_1" || len(resp.Results) != 1 || resp.Results[0].Abstract != "abs" || len(resp.Warnings) != 1 {
		t.Fatalf("unexpected SearchResponse: %+v", resp)
	}
}

func TestContentsAsyncAndWait(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/contents":
			raw, _ := io.ReadAll(r.Body)
			var body map[string]any
			_ = json.Unmarshal(raw, &body)
			if body["async"] != true {
				t.Fatalf("expected async=true, got %v", body["async"])
			}
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"jobId":"job_1","status":"pending","urlsTotal":1}`))
		case r.Method == http.MethodGet && r.URL.Path == "/contents/jobs/job_1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"jobId":"job_1","status":"completed","urlsTotal":1,"urlsProcessed":1,"results":[{"url":"https://example.com","status":"success","final_url":"https://www.example.com/","http_status":200}]}`))
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	c := New("val_test", WithBaseURL(srv.URL))
	created, err := c.ContentsAsync(context.Background(), &ContentsRequest{
		URLs:   []string{"https://example.com"},
		MaxAge: intPtr(3600),
	})
	if err != nil || created.JobID != "job_1" {
		t.Fatalf("ContentsAsync failed: %+v, %v", created, err)
	}
	job, err := c.WaitForContentsJob(context.Background(), "job_1", time.Millisecond)
	if err != nil || job.Status != "completed" || job.Results[0].FinalURL != "https://www.example.com/" {
		t.Fatalf("WaitForContentsJob failed: %+v, %v", job, err)
	}
}

func TestDeepResearchBatchDatasourcesWorkflows(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/deepresearch/tasks":
			_, _ = w.Write([]byte(`{"deepresearch_id":"dr_1","status":"queued","research_mode":"instant"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/deepresearch/tasks/dr_1/assets/img_1":
			if r.Header.Get("x-api-key") != "" {
				t.Fatalf("expected token auth without x-api-key")
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte{0x89, 0x50, 0x4e, 0x47})
		case r.Method == http.MethodPost && r.URL.Path == "/deepresearch/batches":
			_, _ = w.Write([]byte(`{"batch_id":"b_1","status":"open"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/datasources":
			_, _ = w.Write([]byte(`{"datasources":[{"id":"valyu/valyu-arxiv","name":"arXiv","description":"Papers","category":"research","type":"paper"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/workflows":
			_, _ = w.Write([]byte(`{"workflows":[{"slug":"due-diligence","title":"DD"}],"total":1}`))
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	c := New("val_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	dr, err := c.DeepResearchCreate(ctx, &DeepResearchCreateRequest{Query: "test", Mode: "instant"})
	if err != nil || dr.DeepResearchID != "dr_1" || dr.Mode != "instant" {
		t.Fatalf("DeepResearchCreate failed: %+v, %v", dr, err)
	}

	asset, err := c.DeepResearchGetAssets(ctx, "dr_1", "img_1", "tok_1")
	if err != nil || asset.ContentType != "image/png" || len(asset.Data) != 4 {
		t.Fatalf("DeepResearchGetAssets failed: %+v, %v", asset, err)
	}

	batch, err := c.BatchCreate(ctx, &CreateBatchRequest{Name: "Q4", Mode: "fast"})
	if err != nil || batch.BatchID != "b_1" {
		t.Fatalf("BatchCreate failed: %+v, %v", batch, err)
	}

	ds, err := c.DatasourcesList(ctx, "research")
	if err != nil || len(ds) != 1 || ds[0].ID != "valyu/valyu-arxiv" {
		t.Fatalf("DatasourcesList failed: %+v, %v", ds, err)
	}

	wfs, err := c.WorkflowsList(ctx, &WorkflowsListOptions{Scope: "all", Expand: true})
	if err != nil || len(wfs.Workflows) != 1 {
		t.Fatalf("WorkflowsList failed: %+v, %v", wfs, err)
	}
}

func TestMonitorCRUDAlertsFeedbackAndProblemError(t *testing.T) {
	monitorID := "11111111-1111-4111-8111-111111111111"
	alertID := "22222222-2222-4222-8222-222222222222"
	sampleMonitor := `{"id":"` + monitorID + `","name":"CRISPR","query":"in vivo CRISPR","sources":["arxiv","patents_us"],"active":true,"webhook_url":"https://example.com/hook","email_alerts":true,"email_recipients":["alice@example.com"],"digest":null,"deep_research":null,"webhook_secret":"` + strings.Repeat("s", 64) + `","created_at":"2026-10-28T10:00:00Z","updated_at":"2026-10-28T10:00:00Z"}`

	step := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step++
		switch step {
		case 1: // POST /monitor
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(sampleMonitor))
		case 2: // PATCH /monitor/{id} with explicit null
			raw, _ := io.ReadAll(r.Body)
			var body map[string]any
			_ = json.Unmarshal(raw, &body)
			val, exists := body["email_recipients"]
			if !exists || val != nil {
				t.Fatalf("expected explicit null email_recipients, got exists=%v val=%v", exists, val)
			}
			if _, hasQuery := body["query"]; hasQuery {
				t.Fatalf("expected omitted query, got %v", body["query"])
			}
			_, _ = w.Write([]byte(sampleMonitor))
		case 3: // GET /monitor/alerts (including null score and story_id)
			if !strings.Contains(r.URL.RawQuery, "since=2026-11-10T00%3A00%3A00%2B00%3A00") {
				t.Fatalf("expected encoded + in since, got %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"alerts":[{"id":"` + alertID + `","monitor_id":"` + monitorID + `","monitor_name":"CRISPR","query":"in vivo CRISPR","story_id":"story:1","item":{"title":"Paper","url":"https://arxiv.org/abs/1","authors":[],"published_at":null,"doi":null,"source":"arxiv","categories":[],"journal":null},"score":null,"status":"alert_only","status_reason":null,"deepresearch_id":null,"matched_at":"2026-11-10T01:00:00Z","started_at":null}],"has_more":false}`))
		case 4: // POST /monitor/alerts/{id}/feedback
			_, _ = w.Write([]byte(`{"alert_id":"` + alertID + `","item_title":"Paper","is_match":true,"feedback":"great","created_at":"2026-10-28T12:00:00Z"}`))
		case 5: // PATCH /monitor/{id} pause
			raw, _ := io.ReadAll(r.Body)
			if string(raw) != `{"active":false}` {
				t.Fatalf("expected pause body {\"active\":false}, got %s", string(raw))
			}
			_, _ = w.Write([]byte(sampleMonitor))
		case 6: // PATCH /monitor/{id} resume
			raw, _ := io.ReadAll(r.Body)
			if string(raw) != `{"active":true}` {
				t.Fatalf("expected resume body {\"active\":true}, got %s", string(raw))
			}
			_, _ = w.Write([]byte(sampleMonitor))
		case 7: // 409 RFC 9457 Problem
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"code":"monitor_exists","detail":"Duplicate monitor.","hint":"Update existing.","instance":"tx_999"}`))
		default:
			t.Fatalf("unexpected request #%d: %s %s", step, r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	c := New("val_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	mon, err := c.MonitorCreate(ctx, &MonitorCreateRequest{
		Query:           "in vivo CRISPR",
		Name:            Value("CRISPR"),
		Sources:         Value([]string{"arxiv", "patents_us"}),
		EmailAlerts:     boolPtr(true),
		EmailRecipients: Value([]string{"alice@example.com"}),
		Extract: Value(MonitorExtract{
			Schema: map[string]any{"type": "object", "properties": map[string]any{"method": map[string]any{"type": "string"}}},
		}),
	})
	if err != nil || len(mon.WebhookSecret) != 64 {
		t.Fatalf("MonitorCreate failed: %+v, %v", mon, err)
	}

	_, err = c.MonitorUpdate(ctx, monitorID, &MonitorUpdateRequest{
		Active:          boolPtr(false),
		EmailRecipients: Null[[]string](),
	})
	if err != nil {
		t.Fatalf("MonitorUpdate failed: %v", err)
	}

	alerts, err := c.MonitorAlertsList(ctx, &MonitorAlertsListOptions{
		Since: "2026-11-10T00:00:00+00:00",
		Limit: 10,
	})
	if err != nil || alerts.HasMore || len(alerts.Alerts) != 1 {
		t.Fatalf("MonitorAlertsList failed: %+v, %v", alerts, err)
	}
	if alerts.Alerts[0].Score != nil || alerts.Alerts[0].StoryID == nil || *alerts.Alerts[0].StoryID != "story:1" {
		t.Fatalf("expected nil score and story_id=story:1, got %+v", alerts.Alerts[0])
	}

	fb, err := c.MonitorFeedbackSubmit(ctx, alertID, &MonitorFeedbackRequest{
		IsMatch:  true,
		Feedback: Value("great"),
	})
	if err != nil || !fb.IsMatch {
		t.Fatalf("MonitorFeedbackSubmit failed: %+v, %v", fb, err)
	}

	if _, err := c.MonitorPause(ctx, monitorID); err != nil {
		t.Fatalf("MonitorPause failed: %v", err)
	}
	if _, err := c.MonitorResume(ctx, monitorID); err != nil {
		t.Fatalf("MonitorResume failed: %v", err)
	}

	_, err = c.MonitorCreate(ctx, &MonitorCreateRequest{Query: "dup"})
	var prob *ProblemError
	if !errors.As(err, &prob) || prob.StatusCode != 409 || prob.Code != "monitor_exists" || prob.RequestID != "tx_999" {
		t.Fatalf("expected ProblemError 409 monitor_exists, got %#v", err)
	}
}

// Protects the digest/deep_research shape: both decode as nil when the API returns null and as
// objects when set, and an update sends Null as an explicit JSON null while unset fields stay out.
// Fails if Monitor goes back to a non-pointer deep_research (a null would read as research on with
// empty settings), if the legacy enabled/run keys come back into requests, or if Null is dropped
// (the API would leave research on).
func TestMonitorDigestAndDeepResearchShape(t *testing.T) {
	var off Monitor
	if err := json.Unmarshal([]byte(`{"id":"m1","query":"q","digest":null,"deep_research":null}`), &off); err != nil {
		t.Fatal(err)
	}
	if off.Digest != nil || off.DeepResearch != nil {
		t.Fatalf("expected nil digest and deep_research, got %+v %+v", off.Digest, off.DeepResearch)
	}

	var on Monitor
	if err := json.Unmarshal([]byte(`{"id":"m1","query":"q","digest":{"every":"week","at":"09:00","timezone":"Europe/London","days":[1,4],"next_run_at":"2026-12-14T09:00:00Z"},"deep_research":{"mode":"fast","query":null,"settings":{"output_formats":["markdown"]}}}`), &on); err != nil {
		t.Fatal(err)
	}
	d, r := on.Digest, on.DeepResearch
	if d == nil || d.Every != "week" || d.At != "09:00" || d.Timezone != "Europe/London" || len(d.Days) != 2 || d.Days[1] != 4 || d.NextRunAt == nil || *d.NextRunAt != "2026-12-14T09:00:00Z" {
		t.Fatalf("digest not decoded: %+v", d)
	}
	if r == nil || r.Mode != "fast" || r.Query != nil || r.Settings["output_formats"] == nil {
		t.Fatalf("deep_research not decoded: %+v", r)
	}

	create, _ := json.Marshal(MonitorCreateRequest{
		Query:        "q",
		Digest:       Value(MonitorDigest{Every: "day", At: "09:00", Timezone: "Europe/London"}),
		DeepResearch: Value(MonitorDeepResearchOptions{}),
	})
	if want := `{"deep_research":{},"digest":{"every":"day","at":"09:00","timezone":"Europe/London"},"query":"q"}`; string(create) != want {
		t.Fatalf("create body\n got %s\nwant %s", create, want)
	}

	update, _ := json.Marshal(MonitorUpdateRequest{DeepResearch: Null[MonitorDeepResearchOptions]()})
	if string(update) != `{"deep_research":null}` {
		t.Fatalf("expected only an explicit null deep_research, got %s", update)
	}
}

func TestWebhookSignatureVerification(t *testing.T) {
	secret := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	ts := "1793187461"
	body := []byte(`{"type":"monitor.alert","monitor_id":"11111111-1111-4111-8111-111111111111","alert":{"id":"22222222-2222-4222-8222-222222222222","monitor_id":"11111111-1111-4111-8111-111111111111","query":"in vivo CRISPR base editing","item":{"title":"Lipid nanoparticle delivery of adenine base editors in non-human primates","url":"https://arxiv.org/abs/2610.31703"},"score":0.9712,"status":"started","status_reason":null,"deepresearch_id":"33333333-3333-4333-8333-333333333333","matched_at":"2026-10-28T11:37:00.412+00:00","started_at":"2026-10-28T11:37:36.208+00:00"}}`)
	legacySig := "sha256=63f277815ce88e7a96dfad86549096f07af4620b734867cd481f836539e7b6e0"
	now := 1793187461.0

	if !VerifyContentsWebhookSignature(body, legacySig, ts, secret) {
		t.Fatal("expected valid contents signature")
	}
	if !VerifyMonitorWebhookSignature(body, legacySig, ts, secret, &MonitorWebhookVerifyOptions{NowSeconds: &now}) {
		t.Fatal("expected valid legacy monitor signature")
	}
	late := now + 301
	if VerifyMonitorWebhookSignature(body, legacySig, ts, secret, &MonitorWebhookVerifyOptions{NowSeconds: &late}) {
		t.Fatal("expected expired timestamp to fail")
	}

	// Standard Webhooks v1
	webhookID := "22222222-2222-4222-8222-222222222222:started"
	stdSig := "v1,X+wO0WqAM8FSclu6Des7C281/cdMEH9bp2wvyeOCdgg="

	if !VerifyMonitorWebhookSignature(body, stdSig, ts, secret, &MonitorWebhookVerifyOptions{WebhookID: webhookID, NowSeconds: &now}) {
		t.Fatal("expected valid Standard Webhooks signature")
	}
	if !VerifyMonitorWebhookSignature(body, "v1,bad "+stdSig, ts, "whsec_"+secret, &MonitorWebhookVerifyOptions{WebhookID: webhookID, NowSeconds: &now}) {
		t.Fatal("expected valid whsec_ and multi-sig Standard Webhooks signature")
	}
	if VerifyMonitorWebhookSignature(body, stdSig, ts, secret, &MonitorWebhookVerifyOptions{WebhookID: "msg_other", NowSeconds: &now}) {
		t.Fatal("expected wrong webhook-id to fail")
	}

	// Fractional and malformed timestamps must be rejected
	if VerifyMonitorWebhookSignature(body, stdSig, "1793187461.5", secret, &MonitorWebhookVerifyOptions{WebhookID: webhookID, NowSeconds: &now}) {
		t.Fatal("expected fractional timestamp to fail")
	}
	if VerifyMonitorWebhookSignature(body, "", ts, secret, &MonitorWebhookVerifyOptions{WebhookID: webhookID, NowSeconds: &now}) {
		t.Fatal("expected empty signature to fail")
	}
	nan := math.NaN()
	if VerifyMonitorWebhookSignature(body, stdSig, ts, secret, &MonitorWebhookVerifyOptions{WebhookID: webhookID, ToleranceSeconds: &nan, NowSeconds: &now}) {
		t.Fatal("expected NaN tolerance to fail")
	}

	// One-line header verification (Standard Webhooks and legacy fallback)
	stdHeaders := http.Header{}
	stdHeaders.Set("webhook-id", webhookID)
	stdHeaders.Set("webhook-timestamp", ts)
	stdHeaders.Set("webhook-signature", stdSig)
	if !VerifyMonitorWebhookHeaders(body, stdHeaders, secret, &MonitorWebhookVerifyOptions{NowSeconds: &now}) {
		t.Fatal("expected VerifyMonitorWebhookHeaders to accept Standard Webhooks headers")
	}
	if !VerifyMonitorWebhook(body, stdHeaders, secret, &MonitorWebhookVerifyOptions{NowSeconds: &now}) {
		t.Fatal("expected 1-line Standard Webhooks verification to pass")
	}

	legacyHeaders := http.Header{}
	legacyHeaders.Set("X-Valyu-Timestamp", ts)
	legacyHeaders.Set("X-Valyu-Signature", legacySig)
	if !VerifyMonitorWebhookHeaders(body, legacyHeaders, secret, &MonitorWebhookVerifyOptions{NowSeconds: &now}) {
		t.Fatal("expected VerifyMonitorWebhookHeaders to fall back to X-Valyu-* headers")
	}
	if !VerifyMonitorWebhook(body, legacyHeaders, secret, &MonitorWebhookVerifyOptions{NowSeconds: &now}) {
		t.Fatal("expected 1-line legacy verification to pass")
	}

	if VerifyMonitorWebhookHeaders(body, http.Header{}, secret, &MonitorWebhookVerifyOptions{NowSeconds: &now}) {
		t.Fatal("expected empty headers to fail")
	}
	if VerifyMonitorWebhookHeaders(body, nil, secret, &MonitorWebhookVerifyOptions{NowSeconds: &now}) {
		t.Fatal("expected nil headers to fail")
	}
}

// Protects fields the API adds after this SDK version: they must stay readable
// from Raw on the alert and its item instead of being dropped.
func TestMonitorAlertKeepsUnknownFieldsInRaw(t *testing.T) {
	var alert MonitorAlert
	body := `{"id":"a1","query":"q","item":{"title":"T","nct_id":"NCT05556512"},"status":"alert_only","matched_at":"2026-12-10T00:00:00Z","new_field":{"x":1}}`
	if err := json.Unmarshal([]byte(body), &alert); err != nil {
		t.Fatal(err)
	}
	var top struct {
		NewField struct{ X int } `json:"new_field"`
	}
	var item struct {
		NCTID string `json:"nct_id"`
	}
	if err := json.Unmarshal(alert.Raw, &top); err != nil || top.NewField.X != 1 {
		t.Fatalf("new_field not kept in Raw: %s", alert.Raw)
	}
	if err := json.Unmarshal(alert.Item.Raw, &item); err != nil || item.NCTID != "NCT05556512" {
		t.Fatalf("nct_id not kept in Item.Raw: %s", alert.Item.Raw)
	}
	if alert.Item.Title == nil || *alert.Item.Title != "T" {
		t.Fatalf("named fields still decode: %+v", alert.Item)
	}
}

// Protects the `if alert.Extracted != nil` check: an alert from a monitor without
// an extract schema carries `"extracted": null`, which must decode to nil, not the bytes `null`.
func TestMonitorAlertNullExtractedDecodesToNil(t *testing.T) {
	cases := map[string]bool{
		`{"id":"a1","query":"q","item":{},"status":"alert_only","matched_at":"t","extracted":null}`:             false,
		`{"id":"a1","query":"q","item":{},"status":"alert_only","matched_at":"t"}`:                              false,
		`{"id":"a1","query":"q","item":{},"status":"alert_only","matched_at":"t","extracted":{"method":"LNP"}}`: true,
	}
	for body, want := range cases {
		var alert MonitorAlert
		if err := json.Unmarshal([]byte(body), &alert); err != nil {
			t.Fatal(err)
		}
		if got := alert.Extracted != nil; got != want {
			t.Fatalf("Extracted != nil is %v, want %v for %s (got %q)", got, want, body, alert.Extracted)
		}
	}
}

// Protects the system pause reason on a Monitor: a paused_reason must decode as given,
// including a reason this SDK version does not know yet (a closed enum would fail the
// whole decode), and null must stay nil so an owner pause is not read as a system pause.
func TestMonitorPausedReasonDecodes(t *testing.T) {
	str := func(s string) *string { return &s }
	cases := map[string]*string{
		`{"id":"m1","active":false,"paused_reason":"spend_cap_reached"}`:     str(MonitorPausedSpendCapReached),
		`{"id":"m1","active":false,"paused_reason":"subscription_required"}`: str(MonitorPausedSubscriptionRequired),
		`{"id":"m1","active":false,"paused_reason":"some_future_reason"}`:    str("some_future_reason"),
		`{"id":"m1","active":false,"paused_reason":null}`:                    nil,
	}
	for body, want := range cases {
		var m Monitor
		if err := json.Unmarshal([]byte(body), &m); err != nil {
			t.Fatalf("decode %s: %v", body, err)
		}
		if (m.PausedReason == nil) != (want == nil) || (want != nil && *m.PausedReason != *want) {
			t.Fatalf("PausedReason for %s: got %v, want %v", body, m.PausedReason, want)
		}
	}
}

// Protects the actionable part of a problem response: a rejected request must tell
// the caller what to do, not only what was wrong.
func TestProblemErrorMessageIncludesHint(t *testing.T) {
	err := &ProblemError{
		StatusCode: 422,
		Code:       "email_recipient_not_member",
		Detail:     "bob@example.com is not a member of your organisation.",
		Hint:       "Use the account email of a member, or leave email_recipients unset.",
	}
	want := "valyu monitor: HTTP 422 (email_recipient_not_member): bob@example.com is not a member of your organisation. Use the account email of a member, or leave email_recipients unset."
	if err.Error() != want {
		t.Fatalf("got %q, want %q", err.Error(), want)
	}
	err.Detail = "bob@example.com is not a member of your organisation"
	if err.Error() != want {
		t.Fatalf("detail without a full stop: got %q, want %q", err.Error(), want)
	}
	err.Hint = ""
	if strings.HasSuffix(err.Error(), " ") {
		t.Fatalf("no trailing space without a hint: %q", err.Error())
	}
}

// Protects the wire mapping of the webhook test result: status_code and error describe
// the receiver's answer and must land on ReceiverStatusCode and ReceiverError.
func TestMonitorTestWebhookReportsReceiverAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/monitor/m1/webhook/test" {
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"delivered":false,"status_code":500,"error":"receiver returned 500"}`))
	}))
	defer srv.Close()

	res, err := New("val_test", WithBaseURL(srv.URL)).MonitorTestWebhook(context.Background(), "m1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Delivered || res.ReceiverStatusCode == nil || *res.ReceiverStatusCode != 500 || res.ReceiverError == nil || *res.ReceiverError != "receiver returned 500" {
		t.Fatalf("unexpected webhook test result: %+v", res)
	}
}

// Protects clinical trial and patent alerts: their structured facts must decode,
// including null values and a changes list of mixed value types.
func TestMonitorAlertClinicalTrialAndPatentFactsDecode(t *testing.T) {
	var alert MonitorAlert
	body := `{"id":"a1","query":"q","item":{"title":"T"},"status":"alert_only","matched_at":"2026-12-10T00:00:00Z",
		"clinical_trial":{"nct_id":"NCT05556512","is_new":false,"overall_status":"COMPLETED","phases":["PHASE3"],"enrollment":null,"has_results":false,
		"changes":[{"field":"overall_status","from":"ACTIVE_NOT_RECRUITING","to":"COMPLETED"},{"field":"enrollment","from":400,"to":512}]},
		"patent":{"patent_uid":"US:12345678","kind_code":"B2","assignee":null}}`
	if err := json.Unmarshal([]byte(body), &alert); err != nil {
		t.Fatal(err)
	}
	ct := alert.ClinicalTrial
	if ct == nil || ct.NCTID == nil || *ct.NCTID != "NCT05556512" || ct.Enrollment != nil || len(ct.Changes) != 2 {
		t.Fatalf("clinical_trial not decoded: %+v", ct)
	}
	if string(ct.Changes[1].From) != "400" || string(ct.Changes[0].To) != `"COMPLETED"` {
		t.Fatalf("changes values not kept: %+v", ct.Changes)
	}
	if alert.Patent == nil || alert.Patent.KindCode == nil || *alert.Patent.KindCode != "B2" || alert.Patent.Assignee != nil {
		t.Fatalf("patent not decoded: %+v", alert.Patent)
	}
}
