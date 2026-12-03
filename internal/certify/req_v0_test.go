package certify

import (
	"context"
	"testing"

	"github.com/teamthy/meterly/internal/money"
	"github.com/teamthy/meterly/internal/providers"
	"github.com/teamthy/meterly/internal/providers/paystack"
	"github.com/teamthy/meterly/internal/providers/paystack/paystacktest"
	"github.com/teamthy/meterly/internal/providers/vtpass/vtpasstest"
)

func TestREQ002_PaystackCertificationScenarios(t *testing.T) {
	f := paystacktest.New("sk_test_fake")
	t.Cleanup(f.Close)
	results := Paystack(context.Background(), PaystackConfig{
		SecretKey: "sk_test_fake", BaseURL: f.URL, Email: "certify@example.com",
	})
	requireNamedPass(t, results, "card_success", "card_decline", "webhook_valid_signature", "webhook_invalid_signature")

	client, err := paystack.New(paystack.Config{SecretKey: "sk_test_fake", BaseURL: f.URL})
	if err != nil {
		t.Fatal(err)
	}
	initRes, err := client.InitializePayment(context.Background(), providers.PaymentInit{
		Reference: newRef("bank"), Amount: money.New(10_000, money.NGN), Email: "bank@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	f.SetTxnAuthorization(initRes.ProviderRef, &paystacktest.CardAuth{Channel: "bank_transfer"})
	f.Pay(initRes.ProviderRef, 10_000)
	v, err := client.VerifyPayment(context.Background(), initRes.ProviderRef)
	if err != nil || v.Status != providers.PaymentSucceeded {
		t.Fatalf("bank transfer success: %+v %v", v, err)
	}
}

func TestREQ003_VTPassCertificationScenarios(t *testing.T) {
	f := vtpasstest.New("api", "secret")
	t.Cleanup(f.Close)
	results := VTPass(context.Background(), VTPassConfig{
		APIKey: "api", SecretKey: "secret", Phone: "08012345678", BaseURL: f.URL,
	})
	requireNamedPass(t, results, "meter_verification", "vend_success", "vend_definite_failure", "status_query", "timeout_then_status_query_no_second_vend")
}

func requireNamedPass(t *testing.T, results []Result, names ...string) {
	t.Helper()
	got := map[string]Result{}
	for _, r := range results {
		got[r.Scenario] = r
	}
	for _, name := range names {
		r, ok := got[name]
		if !ok {
			t.Errorf("report missing scenario %q", name)
			continue
		}
		if r.Status != StatusPass {
			t.Errorf("%s status=%s err=%s detail=%s", name, r.Status, r.Error, r.Detail)
		}
	}
}
