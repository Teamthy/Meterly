package receipts

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/teamthy/meterly/internal/meters"
	"github.com/teamthy/meterly/internal/money"
	tx "github.com/teamthy/meterly/internal/transactions"
)

func TestREQ032_ReceiptExcludesToken(t *testing.T) {
	id := uuid.New()
	meter := &meters.Meter{ID: id, Masked: "*******5678", DiscoCode: "IKEDC"}
	tnx := &tx.Transaction{
		ID: uuid.New(), MeterID: id,
		Amount: money.New(100, money.NGN), Fee: money.New(5, money.NGN), Total: money.New(105, money.NGN),
		Payment: tx.PayConfirmed, Vending: tx.VendConfirmed, Delivery: tx.DelConfirmed, DeliveryMethod: tx.MethodToken,
		TokenCiphertext: []byte("26362054405982757802"), CheckoutURL: "PRIVATE",
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	r, err := Build(tnx, meter)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(r)
	s := string(b)
	if strings.Contains(s, "26362054405982757802") {
		t.Fatalf("receipt leaked token: %s", s)
	}
	TestBuildIsMinimalAndStatusHonest(t)
}
