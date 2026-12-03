package heshttp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/teamthy/meterly/internal/money"
	"github.com/teamthy/meterly/internal/providers"
	"github.com/teamthy/meterly/internal/providers/heshttp"
	"github.com/teamthy/meterly/internal/providers/heshttp/hestest"
)

func testSecrets() (out, in string) {
	return strings.Repeat("o", 32), strings.Repeat("i", 32)
}

func newPair(t *testing.T) (*hestest.Fake, *heshttp.Client) {
	t.Helper()
	out, in := testSecrets()
	fake := hestest.New(out)
	t.Cleanup(fake.Close)
	c, err := heshttp.New(heshttp.Config{
		BaseURL:            fake.URL,
		OutboundHMACSecret: out,
		InboundHMACSecret:  in,
		HTTPClient:         &http.Client{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	return fake, c
}

func signedWebhook(secret string, body []byte, at time.Time) *http.Request {
	ts, sig := heshttp.SignAt(secret, http.MethodPost, heshttp.WebhookPath, "", body, at)
	req := httptest.NewRequest(http.MethodPost, heshttp.WebhookPath, bytes.NewReader(body))
	req.Header.Set(heshttp.TimestampHeader, ts)
	req.Header.Set(heshttp.SignatureHeader, sig)
	return req
}

func TestHESHTTPCreditAndWebhook(t *testing.T) {
	_, in := testSecrets()
	fake, c := newPair(t)

	ctx := context.Background()
	el, reach, err := c.CheckEligibility(ctx, "70011112222")
	if err != nil || !el || reach == nil || !*reach {
		t.Fatalf("eligible 7…: %v %v %v", el, reach, err)
	}
	el, _, err = c.CheckEligibility(ctx, "45011112222")
	if err != nil || el {
		t.Fatalf("keypad must not be eligible without Allow: %v %v", el, err)
	}

	req := providers.RemoteCreditRequest{
		TransactionID: "txn-1", MeterNumber: "70011112222", Token: "123456789012345678901234",
		Amount: money.New(500000, money.NGN), IdempotencyKey: "credit:aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
	}
	res, err := c.InitiateCredit(ctx, req)
	if err != nil || res.Status != providers.CreditAccepted || res.ProviderRef == "" {
		t.Fatalf("initiate: %+v %v", res, err)
	}
	again, err := c.InitiateCredit(ctx, req)
	if err != nil || again.ProviderRef != res.ProviderRef || again.Status != providers.CreditAccepted {
		t.Fatalf("idempotent initiate: %+v %v", again, err)
	}

	fake.Settle()
	got, err := c.GetCreditStatus(ctx, req.IdempotencyKey)
	if err != nil || got.Status != providers.CreditConfirmed {
		t.Fatalf("after settle: %+v %v", got, err)
	}

	body, _ := json.Marshal(map[string]string{"idempotency_key": req.IdempotencyKey})
	wh, err := c.ParseWebhook(signedWebhook(in, body, time.Now()), body)
	if err != nil || !wh.Relevant || wh.IdempotencyKey != req.IdempotencyKey {
		t.Fatalf("webhook: %+v %v", wh, err)
	}
	bad := signedWebhook(in, body, time.Now())
	bad.Header.Set(heshttp.SignatureHeader, "deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef")
	if _, err := c.ParseWebhook(bad, body); !errors.Is(err, providers.ErrBadSignature) {
		t.Fatalf("forged webhook: %v", err)
	}

	missing, err := c.GetCreditStatus(ctx, "credit:00000000-0000-0000-0000-000000000000")
	if err != nil || missing.Status != providers.CreditNotFound {
		t.Fatalf("missing: %+v %v", missing, err)
	}
}

func TestHESHTTPAmbiguousOnLostAck(t *testing.T) {
	_, c := newPair(t)
	_, err := c.InitiateCredit(context.Background(), providers.RemoteCreditRequest{
		TransactionID: "txn-77", MeterNumber: "77011112222", Token: "tok",
		Amount: money.New(100000, money.NGN), IdempotencyKey: "credit:bbbbbbbb-bbbb-cccc-dddd-eeeeeeeeeeee",
	})
	if !providers.IsAmbiguous(err) {
		t.Fatalf("77… must be ambiguous after apply: %v", err)
	}
	got, err := c.GetCreditStatus(context.Background(), "credit:bbbbbbbb-bbbb-cccc-dddd-eeeeeeeeeeee")
	if err != nil || got.Status != providers.CreditConfirmed {
		t.Fatalf("requery after lost ack: %+v %v", got, err)
	}
}
