package heshttp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/teamthy/meterly/internal/money"
	"github.com/teamthy/meterly/internal/providers"
	"github.com/teamthy/meterly/internal/providers/heshttp"
)

func creditReq(key, meter string) providers.RemoteCreditRequest {
	return providers.RemoteCreditRequest{
		TransactionID: "txn", MeterNumber: meter, Token: "123456789012345678901234",
		Amount: money.New(500000, money.NGN), IdempotencyKey: key,
	}
}

func TestREQ058_ChangingAnyPartFailsVerification(t *testing.T) {
	out, _ := testSecrets()
	fake, _ := newPair(t)
	body := []byte(`{"meter_number":"70011112222"}`)
	at := time.Now()
	ts, sig := heshttp.SignAt(out, http.MethodPost, "/eligibility", "", body, at)

	post := func(method, path, query, timestamp, signature string, payload []byte) int {
		u := fake.URL + path
		if query != "" {
			u += "?" + query
		}
		req, err := http.NewRequest(method, u, bytes.NewReader(payload))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set(heshttp.TimestampHeader, timestamp)
		req.Header.Set(heshttp.SignatureHeader, signature)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		_, _ = io.Copy(io.Discard, res.Body)
		return res.StatusCode
	}

	if code := post(http.MethodPost, "/eligibility", "", ts, sig, body); code != 200 {
		t.Fatalf("valid request %d", code)
	}

	t.Run("method", func(t *testing.T) {
		ts, sig := heshttp.SignAt(out, http.MethodPost, "/eligibility", "", body, time.Now())
		if code := post(http.MethodPut, "/eligibility", "", ts, sig, body); code != 401 {
			t.Fatalf("method change %d", code)
		}
	})
	t.Run("path", func(t *testing.T) {
		ts, sig := heshttp.SignAt(out, http.MethodPost, "/eligibility", "", body, time.Now())
		if code := post(http.MethodPost, "/credit", "", ts, sig, body); code != 401 {
			t.Fatalf("path change %d", code)
		}
	})
	t.Run("query", func(t *testing.T) {
		q := "idempotency_key=credit%3Ax"
		ts, sig := heshttp.SignAt(out, http.MethodGet, "/credit", q, nil, time.Now())
		if code := post(http.MethodGet, "/credit", "idempotency_key=credit%3Ay", ts, sig, nil); code != 401 {
			t.Fatalf("query change %d", code)
		}
	})
	t.Run("timestamp", func(t *testing.T) {
		ts, sig := heshttp.SignAt(out, http.MethodPost, "/eligibility", "", body, time.Now())
		other := strconv.FormatInt(time.Now().Unix()+1, 10)
		if other == ts {
			other = strconv.FormatInt(time.Now().Unix()+2, 10)
		}
		if code := post(http.MethodPost, "/eligibility", "", other, sig, body); code != 401 {
			t.Fatalf("timestamp change %d", code)
		}
	})
	t.Run("body", func(t *testing.T) {
		ts, sig := heshttp.SignAt(out, http.MethodPost, "/eligibility", "", body, time.Now())
		if code := post(http.MethodPost, "/eligibility", "", ts, sig, []byte(`{"meter_number":"70000000000"}`)); code != 401 {
			t.Fatalf("body change %d", code)
		}
	})
}

func TestREQ058_UnsignedStatusQuery401(t *testing.T) {
	fake, _ := newPair(t)
	res, err := http.Get(fake.URL + "/credit?idempotency_key=credit%3Ax")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("unsigned GET /credit %d", res.StatusCode)
	}
}

func TestREQ059_StaleTimestampRejected(t *testing.T) {
	out, _ := testSecrets()
	fake, _ := newPair(t)
	body := []byte(`{"meter_number":"70011112222"}`)
	ts, sig := heshttp.SignAt(out, http.MethodPost, "/eligibility", "", body, time.Now().Add(-301*time.Second))
	req, _ := http.NewRequest(http.MethodPost, fake.URL+"/eligibility", bytes.NewReader(body))
	req.Header.Set(heshttp.TimestampHeader, ts)
	req.Header.Set(heshttp.SignatureHeader, sig)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("stale timestamp %d", res.StatusCode)
	}
}

func TestREQ059_ReplayedSignatureRejected(t *testing.T) {
	out, _ := testSecrets()
	fake, _ := newPair(t)
	body := []byte(`{"meter_number":"70011112222"}`)
	ts, sig := heshttp.SignAt(out, http.MethodPost, "/eligibility", "", body, time.Now())
	send := func() int {
		req, _ := http.NewRequest(http.MethodPost, fake.URL+"/eligibility", bytes.NewReader(body))
		req.Header.Set(heshttp.TimestampHeader, ts)
		req.Header.Set(heshttp.SignatureHeader, sig)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	if code := send(); code != 200 {
		t.Fatalf("first %d", code)
	}
	if code := send(); code != 401 {
		t.Fatalf("replay %d", code)
	}
}

func TestREQ059_SameSecondRetryIsNotReplay(t *testing.T) {
	_, c := newPair(t)
	ctx := context.Background()
	el, _, err := c.CheckEligibility(ctx, "70011112222")
	if err != nil || !el {
		t.Fatalf("first eligibility: %v %v", el, err)
	}
	el, _, err = c.CheckEligibility(ctx, "70011112222")
	if err != nil || !el {
		t.Fatalf("same-second eligibility must not look like a replay: %v %v", el, err)
	}
	req := creditReq("credit:aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", "70011112222")
	first, err := c.InitiateCredit(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	again, err := c.InitiateCredit(ctx, req)
	if err != nil {
		t.Fatalf("same-second credit retry: %v", err)
	}
	if again.ProviderRef != first.ProviderRef {
		t.Fatalf("retry must 409+requery, %s vs %s", again.ProviderRef, first.ProviderRef)
	}
}

func TestREQ059_InboundWebhookReplayRejected(t *testing.T) {
	_, in := testSecrets()
	_, c := newPair(t)
	body, _ := json.Marshal(map[string]string{"idempotency_key": "credit:aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"})
	req := signedWebhook(in, body, time.Now())
	if _, err := c.ParseWebhook(req, body); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ParseWebhook(req, body); !errors.Is(err, providers.ErrBadSignature) {
		t.Fatalf("replayed webhook: %v", err)
	}
}

func TestREQ060_InboundSecretRejectedOnOutbound(t *testing.T) {
	out, in := testSecrets()
	fake, _ := newPair(t)
	body := []byte(`{"meter_number":"70011112222"}`)
	ts, sig := heshttp.SignAt(in, http.MethodPost, "/eligibility", "", body, time.Now())
	req, _ := http.NewRequest(http.MethodPost, fake.URL+"/eligibility", bytes.NewReader(body))
	req.Header.Set(heshttp.TimestampHeader, ts)
	req.Header.Set(heshttp.SignatureHeader, sig)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("inbound secret on outbound request %d (want 401); outbound secret %q", res.StatusCode, out[:4])
	}
}

func TestREQ061_LostAckFaultInjection(t *testing.T) {
	fake, c := newPair(t)
	fake.LoseNextAck()
	key := "credit:ffffffff-bbbb-cccc-dddd-eeeeeeeeeeee"
	_, err := c.InitiateCredit(context.Background(), creditReq(key, "70011112222"))
	if !providers.IsAmbiguous(err) {
		t.Fatalf("lost ack: %v", err)
	}
	if !fake.Has(key) {
		t.Fatal("credit must be stored before the lost ack")
	}
	got, err := c.GetCreditStatus(context.Background(), key)
	if err != nil || got.Status != providers.CreditConfirmed {
		t.Fatalf("status after lost ack: %+v %v", got, err)
	}
}

func TestREQ060_WebhookRejectsOutboundSecret(t *testing.T) {
	out, _ := testSecrets()
	_, c := newPair(t)
	body, _ := json.Marshal(map[string]string{"idempotency_key": "credit:aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"})
	req := signedWebhook(out, body, time.Now())
	if _, err := c.ParseWebhook(req, body); !errors.Is(err, providers.ErrBadSignature) {
		t.Fatalf("outbound secret on inbound webhook: %v", err)
	}
}

func TestREQ060_ClientRejectsShortSecret(t *testing.T) {
	_, err := heshttp.New(heshttp.Config{
		BaseURL:            "http://127.0.0.1:9",
		OutboundHMACSecret: strings.Repeat("o", 31),
		InboundHMACSecret:  strings.Repeat("i", 32),
	})
	if err == nil {
		t.Fatal("31-byte outbound secret must fail")
	}
}

func TestREQ061_CreditHTTP400And422AreRejection(t *testing.T) {
	for _, code := range []int{400, 422} {
		fake, c := newPair(t)
		fake.QueueCreditHTTP(code)
		res, err := c.InitiateCredit(context.Background(), creditReq("credit:dddddddd-bbbb-cccc-dddd-eeeeeeeeeeee", "70011112222"))
		if err != nil {
			t.Fatalf("HTTP %d: %v", code, err)
		}
		if res.Status != providers.CreditFailed || res.FailureCode != "HES_REJECTED" {
			t.Fatalf("HTTP %d: %+v", code, res)
		}
		if fake.Stored() != 0 {
			t.Fatalf("HTTP %d stored a credit", code)
		}
	}
}

func TestREQ061_RetryableHTTPIsUnknown(t *testing.T) {
	for _, code := range []int{401, 403, 404, 408, 429, 500, 503} {
		fake, c := newPair(t)
		fake.QueueCreditHTTP(code)
		_, err := c.InitiateCredit(context.Background(), creditReq("credit:eeeeeeee-bbbb-cccc-dddd-eeeeeeeeeeee", "70011112222"))
		if !providers.IsAmbiguous(err) {
			t.Fatalf("HTTP %d want UNKNOWN, got %v", code, err)
		}
		if fake.Stored() != 0 {
			t.Fatalf("HTTP %d stored a credit", code)
		}
	}
}

func TestREQ066_ContractDocumentV11(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", "docs", "partner-pack"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var spec string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if strings.Contains(s, "v1.0") {
			t.Errorf("%s still says v1.0", e.Name())
		}
		if e.Name() == "03_INTEGRATION_SPEC.md" {
			spec = s
		}
	}
	for _, want := range []string{
		"v1.1",
		"X-Meterly-Timestamp",
		"X-Meterly-Signature",
		"TOKEN_USED",
		"/v1/webhooks/remote-credit",
		"32",
		"300",
	} {
		if !strings.Contains(spec, want) {
			t.Errorf("spec missing %q", want)
		}
	}
	if strings.Contains(spec, "/v1/webhooks/remote-credit/heshttp") {
		t.Error("spec still documents the old webhook path")
	}
}
