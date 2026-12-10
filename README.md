# Valyu Go SDK

The official Go SDK for the [Valyu](https://valyu.ai) API: search, content extraction and DeepResearch over the web and proprietary sources, from Go 1.22+ with no dependencies outside the standard library.

It covers **Search**, **Contents** (sync and async jobs), **DeepResearch** (including human-in-the-loop checkpoints, deliverables and tools), **Batch**, **Datasources**, **Workflows**, **Monitor**, automatic HTTP 429 retries, and **webhook signature verification** (Standard Webhooks `v1` and legacy `X-Valyu-Signature`).

API reference and guides: [docs.valyu.ai](https://docs.valyu.ai). Get an API key at [platform.valyu.ai](https://platform.valyu.ai).

## Installation

```bash
go get github.com/valyuAI/valyu-go@v0.1.1
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	valyu "github.com/valyuAI/valyu-go"
)

func main() {
	// Reads VALYU_API_KEY from the environment (or use valyu.New("your-api-key"))
	client, err := valyu.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Search
	res, err := client.Search(ctx, &valyu.SearchRequest{
		Query:         "in vivo CRISPR base editing",
		MaxNumResults: 5,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Found %d results (tx_id=%s)\n", len(res.Results), res.TxID)
}
```

## Client options

```go
client := valyu.New("your-api-key",
	valyu.WithBaseURL("https://api.valyu.ai/v1"),
	valyu.WithTimeout(60*time.Second),
	valyu.WithMaxRateLimitRetries(2), // default 2; 0 disables automatic 429 retries
)
```

## Monitor API

Monitors watch newly processed academic items (`arxiv`, `pubmed`, `biorxiv`, `medrxiv`, `chemrxiv`, `clinicaltrials`, `patents_us`, `patents_eu`) and record matches as alerts. Monitor is available on every plan until 1 January 2027, billed in credits; from then it needs a subscription plan. A monitor has three independent options, each off when unset or `valyu.Null[T]()`:

- `Digest`: when you hear about matches. Off delivers each match as it happens. `valyu.Value(valyu.MonitorDigest{Every: "week", At: "09:00", Timezone: "Europe/London", Days: []int{1, 4}})` batches them into one delivery per run; `valyu.Value(valyu.MonitorDigest{})` is a daily digest at 09:00 UTC. The returned `Monitor.Digest` also carries `NextRunAt`.
- `DeepResearch`: off by default, so each match is an alert only. `valyu.Value(valyu.MonitorDeepResearchOptions{Mode: "fast"})` starts a paid DeepResearch task per match (or one per digest run with a digest); `valyu.Value(valyu.MonitorDeepResearchOptions{})` uses the defaults, and `valyu.Null[valyu.MonitorDeepResearchOptions]()` on update turns it off. A digest with research delivers its matches with the report, so it needs `EmailAlerts` off.
- `Extract`: structured JSON per match (2 credits each; not combinable with `Digest` or `DeepResearch`).

`Monitor.Digest` and `Monitor.DeepResearch` are `nil` when off.

`Monitor`, `MonitorAlert` and `MonitorAlertItem` keep the JSON the API returned in `Raw`, so a field this SDK version does not name yet can still be decoded from it.

Each active monitor is charged per UTC day for the sources it watches: `arxiv` 40 credits, `pubmed` 20, the other six 5 each. Pin `Sources` to what you need; omitting it watches all 8 for 90 credits/day.

Every API key can create and manage monitors, including a key with a spend cap. A monitor's charges count against the cap of the key that created it, so a capped key is the recommended way to bound what a monitor can spend.

When that key reaches its cap, or the organisation runs out of credits, the system pauses the monitor and sets `Monitor.PausedReason` to `valyu.MonitorPausedSpendCapReached` (`"spend_cap_reached"`) or `valyu.MonitorPausedInsufficientCredits` (`"insufficient_credits"`). It is `nil` while the monitor is active and when you paused it yourself. `MonitorCreate` and `MonitorResume` return a `*valyu.ProblemError` with `StatusCode` 402 and one of those codes when the key or organisation cannot pay today's charge: raise the key's spend cap (`spend_cap_reached`) or top up credits (`insufficient_credits`), then retry. From 1 January 2027, an organisation without a subscription plan has its monitors paused with `valyu.MonitorPausedSubscriptionRequired` (`"subscription_required"`), and every Monitor call, `MonitorCreate` and `MonitorResume` included, returns 403 `subscription_required`: subscribe at `Recovery["upgrade_url"]`, then retry.

`EmailRecipients` takes the account emails of members of your own organisation; any other address is rejected with 422 `email_recipient_not_member`. Leave it unset to email the monitor's owner.

Use `valyu.Value(...)` to set optional nullable fields and `valyu.Null[T]()` to send an explicit JSON `null` (for example, to clear `email_recipients` or `webhook_url` on update):

```go
emailAlerts := true

mon, err := client.MonitorCreate(ctx, &valyu.MonitorCreateRequest{
	Query:       "in vivo CRISPR base editing",
	Name:        valyu.Value("CRISPR delivery"),
	Sources:     valyu.Value([]string{"arxiv", "pubmed", "patents_us", "patents_eu"}), // 40+20+5+5 = 70 credits/day
	WebhookURL:  valyu.Value("https://example.com/hooks/valyu"),
	EmailAlerts: &emailAlerts,
	// Optional: structured JSON output per match (available on alert.Extracted)
	Extract: valyu.Value(valyu.MonitorExtract{
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"delivery_method": map[string]any{"type": "string"},
			},
		},
	}),
})
if err != nil {
	// *valyu.ProblemError carries StatusCode, Code, Detail, Hint and Recovery; Error() includes the hint.
	log.Fatal(err)
}
// Store mon.WebhookSecret now - it is returned only once.

// Pause and resume
if _, err := client.MonitorPause(ctx, mon.ID); err != nil {
	log.Fatal(err)
}
if _, err := client.MonitorResume(ctx, mon.ID); err != nil {
	log.Fatal(err)
}

// Update (clear email_recipients back to owner only)
if _, err := client.MonitorUpdate(ctx, mon.ID, &valyu.MonitorUpdateRequest{
	EmailRecipients: valyu.Null[[]string](),
}); err != nil {
	log.Fatal(err)
}

// Batch matches into a daily 09:00 London digest: one email per run, no research
if _, err := client.MonitorUpdate(ctx, mon.ID, &valyu.MonitorUpdateRequest{
	Extract: valyu.Null[valyu.MonitorExtract](), // JSON output is per match, so it is turned off for a digest
	Digest:  valyu.Value(valyu.MonitorDigest{Every: "day", At: "09:00", Timezone: "Europe/London"}),
}); err != nil {
	log.Fatal(err)
}

// Back to each match as it happens
if _, err := client.MonitorUpdate(ctx, mon.ID, &valyu.MonitorUpdateRequest{
	Digest: valyu.Null[valyu.MonitorDigest](),
}); err != nil {
	log.Fatal(err)
}

// Send a signed monitor.test event and see how your endpoint answered
test, err := client.MonitorTestWebhook(ctx, mon.ID)
if err != nil {
	log.Fatal(err)
}
if !test.Delivered && test.ReceiverError != nil {
	log.Printf("webhook not delivered: %s", *test.ReceiverError)
}

// List alerts & submit feedback
alerts, err := client.MonitorAlertsList(ctx, &valyu.MonitorAlertsListOptions{
	MonitorID: mon.ID,
	Limit:     20,
})
if err != nil {
	log.Fatal(err)
}
for _, a := range alerts.Alerts {
	if a.Extracted != nil {
		fmt.Printf("%s: %s\n", a.ID, a.Extracted)
	}
	if _, err := client.MonitorFeedbackSubmit(ctx, a.ID, &valyu.MonitorFeedbackRequest{
		IsMatch:  true,
		Feedback: valyu.Value("Relevant paper"),
	}); err != nil {
		log.Fatal(err)
	}
}
```

A create that is retried after its first attempt succeeded returns 409 `monitor_exists`, and the secret went to the lost response. Call `MonitorRotateWebhookSecret` with `Recovery["monitor_id"]` to get a new one:

```go
mon, err := client.MonitorCreate(ctx, req)
var prob *valyu.ProblemError
if errors.As(err, &prob) && prob.Code == "monitor_exists" {
	id, _ := prob.Recovery["monitor_id"].(string)
	mon, err = client.MonitorRotateWebhookSecret(ctx, id) // the old secret stops working at once
}
if err != nil {
	log.Fatal(err)
}
log.Printf("monitor %s: store mon.WebhookSecret now", mon.ID)
```

### Clinical trials and patents

Clinical trial alerts also carry `alert.ClinicalTrial`: `NCTID`, `IsNew` (a new registration or an update), `OverallStatus`, `Phases`, `Enrollment`, `HasResults` and `Changes` (each tracked field that moved since the trial's previous revision, with `From` and `To` as raw JSON). One alert is one registry revision, so a study can alert more than once. Patent alerts carry `alert.Patent`: `PatentUID`, `PatentNumber`, `KindCode`, `Assignee`, `FilingDate` and `IPC`. Clinical trials arrive daily, US patents weekly on Tuesdays and European patents on Wednesdays.

### Webhook payloads

Each delivery is a JSON body with a `type`:

- `monitor.alert`: `{type, monitor_id, alert}`, where `alert` decodes into `valyu.MonitorAlert`.
- `monitor.digest`: `{type, monitor_id, deepresearch_id, alerts}`; `deepresearch_id` is `null` when research is off.
- `monitor.test`: `{type, monitor_id, sent_at}`, sent by `MonitorTestWebhook`.
- `monitor.paused`: `{type, monitor_id, paused_reason, paused_at}`, sent once when the system pauses the monitor because the key's spend cap or the organisation's credits cannot pay, or, from 1 January 2027, the organisation has no subscription plan. `paused_reason` is `spend_cap_reached`, `insufficient_credits` or `subscription_required`.

Deliveries are at least once: dedupe on the `webhook-id` header.

### Verify Monitor webhooks

One-line verification using `r.Header` (auto-detects Standard Webhooks `webhook-*` or legacy `X-Valyu-*` headers):

```go
ok := valyu.VerifyMonitorWebhook(rawBody, r.Header, webhookSecret)
```

Or pass individual header values explicitly:

```go
// Standard Webhooks headers (webhook-id, webhook-timestamp, webhook-signature)
ok := valyu.VerifyMonitorWebhookSignature(
	rawBody,
	r.Header.Get("webhook-signature"),
	r.Header.Get("webhook-timestamp"),
	webhookSecret,
	&valyu.MonitorWebhookVerifyOptions{
		WebhookID: r.Header.Get("webhook-id"),
	},
)

// Legacy headers (X-Valyu-Signature, X-Valyu-Timestamp) - omit WebhookID
okLegacy := valyu.VerifyMonitorWebhookSignature(
	rawBody,
	r.Header.Get("X-Valyu-Signature"),
	r.Header.Get("X-Valyu-Timestamp"),
	webhookSecret,
	nil,
)
```

## Other APIs

- **Contents:** `client.Contents`, `client.ContentsAsync`, `client.GetContentsJob`, `client.WaitForContentsJob`
- **DeepResearch:** `client.DeepResearchCreate`, `client.DeepResearchStatus`, `client.DeepResearchWait`, `client.DeepResearchList`, `client.DeepResearchUpdate`, `client.DeepResearchCancel`, `client.DeepResearchDelete`, `client.DeepResearchTogglePublic`, `client.DeepResearchRespond`, `client.DeepResearchGetAssets`
- **Batch:** `client.BatchCreate`, `client.BatchAddTasks`, `client.BatchStatus`, `client.BatchListTasks`, `client.BatchCancel`, `client.BatchList`, `client.BatchWait`
- **Datasources:** `client.DatasourcesList`, `client.DatasourcesCategories`
- **Workflows:** `client.WorkflowsList`, `client.WorkflowsGet`, `client.WorkflowsVersions`, `client.WorkflowsPreview`, `client.WorkflowsCreate`, `client.WorkflowsUpdate`, `client.WorkflowsDelete`
- **Answer:** `client.Answer` (deprecated: the endpoint sunsets on 17 December 2026; use DeepResearch with `Mode: "instant"`)
- **Search feedback:** `client.SubmitFeedback`

## Running tests

```bash
go vet ./...
go test -v -race ./...
```

## License

MIT. See [LICENSE](LICENSE).
