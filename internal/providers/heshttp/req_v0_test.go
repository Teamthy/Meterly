package heshttp_test

import (
	"context"
	"testing"

	"github.com/teamthy/meterly/internal/money"
	"github.com/teamthy/meterly/internal/providers"
)

func TestREQ062_HESHTTPCreditAndWebhook(t *testing.T) {
	TestHESHTTPCreditAndWebhook(t)
}

func TestREQ062_ConflictTriggersStatusQuery(t *testing.T) {
	fake, c := newPair(t)
	req := providers.RemoteCreditRequest{
		TransactionID: "txn-409", MeterNumber: "70011112222", Token: "123456789012345678901234",
		Amount: money.New(500000, money.NGN), IdempotencyKey: "credit:aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
	}
	first, err := c.InitiateCredit(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	statusBefore := fake.StatusN
	creditsBefore := fake.Stored()
	again, err := c.InitiateCredit(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if again.ProviderRef != first.ProviderRef {
		t.Fatalf("409 must requery existing command, got %s vs %s", again.ProviderRef, first.ProviderRef)
	}
	if fake.StatusN <= statusBefore {
		t.Fatal("409 must trigger a status query")
	}
	if fake.Stored() != creditsBefore {
		t.Fatalf("409 must not create a new credit, stored %d -> %d", creditsBefore, fake.Stored())
	}
}

func TestREQ062_HESHTTPAmbiguousOnLostAck(t *testing.T) {
	TestHESHTTPAmbiguousOnLostAck(t)
}
