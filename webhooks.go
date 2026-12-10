package valyu

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// MonitorWebhookVerifyOptions configures VerifyMonitorWebhookSignature and VerifyMonitorWebhookHeaders.
type MonitorWebhookVerifyOptions struct {
	// WebhookID is the Standard Webhooks `webhook-id` header value.
	// When non-empty, verifies `v1,<base64>` HMAC-SHA256 over "<webhook-id>.<timestamp>.<raw body>"
	// using the base64-decoded secret (with or without a `whsec_` prefix).
	// When empty, verifies the legacy `X-Valyu-Signature` (`sha256=<hex>`).
	WebhookID string

	// ToleranceSeconds sets the replay window in seconds (default 300 when nil).
	// Pass a pointer to a negative value (or DisableTimestampCheck: true) to skip.
	ToleranceSeconds *float64

	// DisableTimestampCheck skips timestamp age verification when true.
	DisableTimestampCheck bool

	// NowSeconds overrides the current Unix timestamp (seconds), for deterministic tests.
	NowSeconds *float64
}

func parseUnixTimestampSeconds(ts string) (int64, bool) {
	if ts == "" {
		return 0, false
	}
	for i := 0; i < len(ts); i++ {
		if ts[i] < '0' || ts[i] > '9' {
			return 0, false
		}
	}
	v, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// VerifyContentsWebhookSignature verifies the X-Webhook-Signature header for
// Contents API async job completion webhooks.
//
// Pass the raw request body (not parsed JSON).
func VerifyContentsWebhookSignature(payload []byte, signature, timestamp, secret string) bool {
	if signature == "" || timestamp == "" || secret == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(payload)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}

// VerifyMonitorWebhookSignature verifies a Monitor webhook delivery.
//
// Supports both legacy `X-Valyu-Signature` (`sha256=<hex>`) and Standard Webhooks
// (`webhook-signature` with `v1,<base64>` when opts.WebhookID is set).
// Timestamp must be whole ASCII Unix seconds. Returns false on any malformed input.
func VerifyMonitorWebhookSignature(
	payload []byte,
	signature string,
	timestamp string,
	secret string,
	opts *MonitorWebhookVerifyOptions,
) bool {
	if signature == "" || secret == "" {
		return false
	}
	tsInt, ok := parseUnixTimestampSeconds(timestamp)
	if !ok {
		return false
	}
	tsSeconds := float64(tsInt)

	var o MonitorWebhookVerifyOptions
	if opts != nil {
		o = *opts
	}

	if !o.DisableTimestampCheck {
		tol := 300.0
		if o.ToleranceSeconds != nil {
			tol = *o.ToleranceSeconds
			if math.IsNaN(tol) || math.IsInf(tol, 0) {
				return false
			}
		}
		if tol >= 0 {
			now := float64(time.Now().Unix())
			if o.NowSeconds != nil {
				now = *o.NowSeconds
				if math.IsNaN(now) || math.IsInf(now, 0) {
					return false
				}
			}
			if math.Abs(now-tsSeconds) > tol {
				return false
			}
		}
	}

	if o.WebhookID != "" {
		rawSecret := strings.TrimPrefix(secret, "whsec_")
		if rawSecret == "" {
			return false
		}
		key, err := base64.StdEncoding.DecodeString(rawSecret)
		if err != nil || len(key) == 0 {
			return false
		}
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte(o.WebhookID))
		mac.Write([]byte("."))
		mac.Write([]byte(timestamp))
		mac.Write([]byte("."))
		mac.Write(payload)
		expected := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
		for _, candidate := range strings.Fields(signature) {
			if hmac.Equal([]byte(candidate), []byte(expected)) {
				return true
			}
		}
		return false
	}

	return VerifyContentsWebhookSignature(payload, signature, timestamp, secret)
}

// VerifyMonitorWebhookHeaders verifies a Monitor webhook directly from incoming HTTP headers.
//
// It checks Standard Webhooks headers (`webhook-id`, `webhook-timestamp`, `webhook-signature`)
// first, and falls back to the legacy `X-Valyu-Signature` and `X-Valyu-Timestamp` headers.
func VerifyMonitorWebhookHeaders(
	payload []byte,
	headers http.Header,
	secret string,
	opts *MonitorWebhookVerifyOptions,
) bool {
	if headers == nil {
		return false
	}

	var baseOpts MonitorWebhookVerifyOptions
	if opts != nil {
		baseOpts = *opts
	}

	stdSig := headers.Get("webhook-signature")
	stdTS := headers.Get("webhook-timestamp")
	stdID := headers.Get("webhook-id")
	if stdSig != "" && stdTS != "" && stdID != "" {
		stdOpts := baseOpts
		stdOpts.WebhookID = stdID
		if VerifyMonitorWebhookSignature(payload, stdSig, stdTS, secret, &stdOpts) {
			return true
		}
	}

	legacySig := headers.Get("X-Valyu-Signature")
	legacyTS := headers.Get("X-Valyu-Timestamp")
	if legacySig != "" && legacyTS != "" {
		legacyOpts := baseOpts
		legacyOpts.WebhookID = ""
		return VerifyMonitorWebhookSignature(payload, legacySig, legacyTS, secret, &legacyOpts)
	}

	return false
}

// VerifyMonitorWebhook is a one-line Monitor webhook verifier: pass the raw body,
// incoming request headers (r.Header), and the monitor's webhook_secret.
//
// Auto-detects Standard Webhooks (webhook-id, webhook-timestamp, webhook-signature)
// and falls back to legacy Valyu headers (X-Valyu-Timestamp, X-Valyu-Signature).
func VerifyMonitorWebhook(
	payload []byte,
	headers http.Header,
	secret string,
	opts ...*MonitorWebhookVerifyOptions,
) bool {
	var o *MonitorWebhookVerifyOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	return VerifyMonitorWebhookHeaders(payload, headers, secret, o)
}
