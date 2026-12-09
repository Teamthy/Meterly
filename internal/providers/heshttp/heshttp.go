// Package heshttp is Meterly's signed-HTTP remote-credit adapter.
//
// This is NOT a Hexing, Conlog, Mojec or DisCo AMI client. Those vendor
// APIs are not documented here and must not be invented. heshttp speaks
// Meterly's outbound HES gateway contract v1.1 so that:
//
//   - a partner can implement a thin gateway in front of their HES, or
//   - we can later write a vendor-specific translator that still satisfies
//     providers.RemoteCreditProvider.
//
// Contract (JSON, HMAC-SHA256 over the canonical string
// method\npath\nquery\ntimestamp\nsha256hex(body); headers
// X-Meterly-Timestamp and X-Meterly-Signature; 300s replay window;
// 32-byte secrets per direction):
//
//	POST {base}/eligibility  {"meter_number":"..."}
//	  → {"eligible":true,"reachable":true}
//
//	POST {base}/credit
//	  Idempotency-Key: credit:<txn-uuid>
//	  {"transaction_id","meter_number","token","amount_minor","currency","idempotency_key"}
//	  → {"provider_ref","status":"ACCEPTED|CONFIRMED|FAILED","failure_code","at"}
//
//	GET {base}/credit?idempotency_key=credit:<txn-uuid>
//	  → same body, or {"status":"NOT_FOUND"}
//
// Inbound confirmation (partner → Meterly):
//
//	POST /v1/webhooks/remote-credit
//	  {"idempotency_key":"credit:<txn-uuid>"}
//
// Only HTTP 400 and 422 on InitiateCredit are a definite rejection.
// HTTP 409 triggers one status query and no new credit. Every other
// non-success (401, 403, 404, 408, 429, 5xx, empty body, network) is
// providers.ErrAmbiguous. GetCreditStatus network errors are returned
// as-is. Status ACCEPTED is not delivered. Only CONFIRMED means the
// meter acknowledged.
package heshttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/teamthy/meterly/internal/observability"
	"github.com/teamthy/meterly/internal/providers"
)

const (
	defaultTimeout = 20 * time.Second
	maxBody        = 1 << 20
)

type Config struct {
	BaseURL            string
	OutboundHMACSecret string // Meterly → partner
	InboundHMACSecret  string // partner → Meterly
	HTTPClient         *http.Client
	Replay             ReplayCache
	Now                func() time.Time
}

type Client struct {
	base    string
	out     []byte
	in      []byte
	http    *http.Client
	replay  ReplayCache
	nowFn   func() time.Time
	outSeen *MemoryReplay
}

func New(cfg Config) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	out := strings.TrimSpace(cfg.OutboundHMACSecret)
	in := strings.TrimSpace(cfg.InboundHMACSecret)
	if base == "" {
		return nil, errors.New("heshttp: BaseURL is required")
	}
	if len(out) < MinHMACSecretLen {
		return nil, errors.New("heshttp: OutboundHMACSecret must be at least 32 bytes")
	}
	if len(in) < MinHMACSecretLen {
		return nil, errors.New("heshttp: InboundHMACSecret must be at least 32 bytes")
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: defaultTimeout}
	}
	replay := cfg.Replay
	if replay == nil {
		replay = NewMemoryReplay()
	}
	return &Client{
		base:    base,
		out:     []byte(out),
		in:      []byte(in),
		http:    hc,
		replay:  replay,
		nowFn:   cfg.Now,
		outSeen: NewMemoryReplay(),
	}, nil
}

func (c *Client) Name() string { return Name }

// SetReplay replaces the inbound replay cache (used to attach Redis).
func (c *Client) SetReplay(r ReplayCache) {
	if c == nil || r == nil {
		return
	}
	c.replay = r
}

func (c *Client) now() time.Time {
	if c != nil && c.nowFn != nil {
		return c.nowFn()
	}
	return time.Now()
}

func (c *Client) CheckEligibility(ctx context.Context, meterNumber string) (bool, *bool, error) {
	raw, status, err := c.do(ctx, http.MethodPost, "/eligibility", nil, map[string]any{"meter_number": meterNumber}, "", true)
	if err != nil {
		return false, nil, err
	}
	if status >= 400 {
		return false, nil, nil
	}
	var out struct {
		Eligible  bool  `json:"eligible"`
		Reachable *bool `json:"reachable"`
	}
	if json.Unmarshal(raw, &out) != nil {
		return false, nil, fmt.Errorf("%w: heshttp eligibility unparseable", providers.ErrAmbiguous)
	}
	return out.Eligible, out.Reachable, nil
}

func (c *Client) InitiateCredit(ctx context.Context, req providers.RemoteCreditRequest) (providers.RemoteCreditResult, error) {
	if strings.TrimSpace(req.IdempotencyKey) == "" || strings.TrimSpace(req.MeterNumber) == "" {
		return providers.RemoteCreditResult{Status: providers.CreditFailed, FailureCode: "INVALID_REQUEST"}, nil
	}
	body := map[string]any{
		"transaction_id":  req.TransactionID,
		"meter_number":    req.MeterNumber,
		"token":           req.Token,
		"amount_minor":    req.Amount.Minor,
		"currency":        req.Amount.Currency,
		"idempotency_key": req.IdempotencyKey,
	}
	raw, status, err := c.do(ctx, http.MethodPost, "/credit", nil, body, req.IdempotencyKey, true)
	if err != nil {
		return providers.RemoteCreditResult{}, err
	}
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return providers.RemoteCreditResult{Status: providers.CreditFailed, FailureCode: "HES_REJECTED"}, nil
	case http.StatusConflict:
		return c.GetCreditStatus(ctx, req.IdempotencyKey)
	}
	if status >= 400 {
		return providers.RemoteCreditResult{}, fmt.Errorf("%w: heshttp credit HTTP %d", providers.ErrAmbiguous, status)
	}
	res, err := decodeCredit(raw)
	if err != nil {
		return providers.RemoteCreditResult{}, fmt.Errorf("%w: %v", providers.ErrAmbiguous, err)
	}
	return res, nil
}

func (c *Client) GetCreditStatus(ctx context.Context, idempotencyKey string) (providers.RemoteCreditResult, error) {
	q := url.Values{"idempotency_key": {idempotencyKey}}
	raw, status, err := c.do(ctx, http.MethodGet, "/credit", q, nil, "", false)
	if err != nil {
		return providers.RemoteCreditResult{}, err
	}
	if status == http.StatusUnauthorized {
		return providers.RemoteCreditResult{}, fmt.Errorf("heshttp status HTTP %d", status)
	}
	if status == http.StatusNotFound {
		return providers.RemoteCreditResult{Status: providers.CreditNotFound}, nil
	}
	if status >= 400 {
		return providers.RemoteCreditResult{}, fmt.Errorf("heshttp status HTTP %d", status)
	}
	res, err := decodeCredit(raw)
	if err != nil {
		return providers.RemoteCreditResult{}, err
	}
	return res, nil
}

func (c *Client) ParseWebhook(r *http.Request, body []byte) (providers.RemoteCreditWebhook, error) {
	if r == nil {
		return providers.RemoteCreditWebhook{}, providers.ErrBadSignature
	}
	path := r.URL.EscapedPath()
	if path == "" {
		path = r.URL.Path
	}
	ts := r.Header.Get(TimestampHeader)
	sig := r.Header.Get(SignatureHeader)
	if !Verify(string(c.in), r.Method, path, r.URL.RawQuery, ts, sig, body, c.now(), ReplayWindow) {
		return providers.RemoteCreditWebhook{}, providers.ErrBadSignature
	}
	if c.replay != nil && c.replay.Remember(strings.TrimSpace(sig), ReplayWindow) {
		return providers.RemoteCreditWebhook{}, providers.ErrBadSignature
	}
	var evt struct {
		IdempotencyKey string `json:"idempotency_key"`
	}
	if json.Unmarshal(body, &evt) != nil || strings.TrimSpace(evt.IdempotencyKey) == "" {
		return providers.RemoteCreditWebhook{}, fmt.Errorf("heshttp: malformed webhook")
	}
	return providers.RemoteCreditWebhook{IdempotencyKey: evt.IdempotencyKey, Relevant: true}, nil
}

func decodeCredit(raw []byte) (providers.RemoteCreditResult, error) {
	var out struct {
		ProviderRef string `json:"provider_ref"`
		Status      string `json:"status"`
		FailureCode string `json:"failure_code"`
		At          string `json:"at"`
	}
	if json.Unmarshal(raw, &out) != nil {
		return providers.RemoteCreditResult{}, errors.New("unparseable credit body")
	}
	st := providers.CreditStatus(strings.ToUpper(strings.TrimSpace(out.Status)))
	switch st {
	case providers.CreditAccepted, providers.CreditConfirmed, providers.CreditFailed, providers.CreditNotFound:
	default:
		return providers.RemoteCreditResult{}, fmt.Errorf("unexpected credit status %q", out.Status)
	}
	res := providers.RemoteCreditResult{ProviderRef: out.ProviderRef, Status: st, FailureCode: out.FailureCode}
	if out.At != "" {
		if t, err := time.Parse(time.RFC3339, out.At); err == nil {
			res.At = t.UTC()
		}
	}
	return res, nil
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, payload any, idem string, ambiguousOnNet bool) ([]byte, int, error) {
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			return nil, 0, err
		}
	}
	full := c.base + path
	if len(query) > 0 {
		full += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, full, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idem != "" {
		req.Header.Set("Idempotency-Key", idem)
	}
	c.stamp(req, body)
	observability.InjectHTTP(ctx, req.Header)
	res, err := c.http.Do(req)
	if err != nil {
		if ambiguousOnNet {
			return nil, 0, fmt.Errorf("%w: heshttp %s %s: %v", providers.ErrAmbiguous, method, path, err)
		}
		return nil, 0, fmt.Errorf("heshttp %s %s: %w", method, path, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		if ambiguousOnNet {
			return nil, 0, fmt.Errorf("%w: heshttp read: %v", providers.ErrAmbiguous, err)
		}
		return nil, 0, err
	}
	if res.StatusCode >= 500 {
		if ambiguousOnNet {
			return nil, res.StatusCode, fmt.Errorf("%w: heshttp HTTP %d", providers.ErrAmbiguous, res.StatusCode)
		}
		return raw, res.StatusCode, nil
	}
	if len(bytes.TrimSpace(raw)) == 0 && res.StatusCode < 400 {
		if ambiguousOnNet {
			return nil, res.StatusCode, fmt.Errorf("%w: heshttp empty body", providers.ErrAmbiguous)
		}
	}
	return raw, res.StatusCode, nil
}

func (c *Client) stamp(req *http.Request, body []byte) {
	path := req.URL.EscapedPath()
	if path == "" {
		path = req.URL.Path
	}
	// Timestamp is Unix seconds, so two calls in the same second with the
	// same method/path/query/body would share a signature. Partners reject
	// seen signatures (REQ-059). Bump the timestamp so a legitimate retry
	// or re-validation is not treated as a replay.
	unix := c.now().UTC().Unix()
	var ts, sig string
	for i := 0; i < int(ReplayWindow.Seconds())+1; i++ {
		ts, sig = SignAt(string(c.out), req.Method, path, req.URL.RawQuery, body, time.Unix(unix, 0).UTC())
		if c.outSeen == nil || !c.outSeen.Remember(sig, ReplayWindow) {
			break
		}
		unix++
	}
	req.Header.Set(TimestampHeader, ts)
	req.Header.Set(SignatureHeader, sig)
}

var (
	_ providers.RemoteCreditProvider      = (*Client)(nil)
	_ providers.RemoteCreditWebhookParser = (*Client)(nil)
)
