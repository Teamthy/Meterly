package heshttp_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/teamthy/meterly/internal/money"
	"github.com/teamthy/meterly/internal/providers"
	"github.com/teamthy/meterly/internal/providers/heshttp"
	"github.com/teamthy/meterly/internal/providers/heshttp/hestest"
)

func TestREQ062_HESHTTPCreditAndWebhook(t *testing.T) {
	TestHESHTTPCreditAndWebhook(t)
}

func TestREQ062_ConflictTriggersStatusQuery(t *testing.T) {
	const secret = "test-hes-hmac-secret"
	fake := hestest.New(secret)
	defer fake.Close()
	c, err := heshttp.New(heshttp.Config{BaseURL: fake.URL, HMACSecret: secret, HTTPClient: &http.Client{Timeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
	req := providers.RemoteCreditRequest{
		TransactionID: "txn-409", MeterNumber: "70011112222", Token: "123456789012345678901234",
		Amount: money.New(500000, money.NGN), IdempotencyKey: "credit:aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
	}
	first, err := c.InitiateCredit(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	calls := fake.Calls
	again, err := c.InitiateCredit(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if again.ProviderRef != first.ProviderRef {
		t.Fatalf("409 must requery existing command, got %s vs %s", again.ProviderRef, first.ProviderRef)
	}
	if fake.Calls <= calls {
		t.Fatal("409 must trigger a status query")
	}
}

func TestREQ062_HESHTTPAmbiguousOnLostAck(t *testing.T) {
	TestHESHTTPAmbiguousOnLostAck(t)
}
