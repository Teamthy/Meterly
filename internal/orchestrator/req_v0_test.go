package orchestrator_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/teamthy/meterly/internal/audit"
	"github.com/teamthy/meterly/internal/orchestrator"
	"github.com/teamthy/meterly/internal/pilot"
	"github.com/teamthy/meterly/internal/providers"
	"github.com/teamthy/meterly/internal/uxcopy"
	tx "github.com/teamthy/meterly/internal/transactions"
)

func TestREQ005_WalletAlertWithinFiveMinutes(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		var alerts []orchestrator.OperatorAlert
		e.o.SetOperatorAlerter(func(a orchestrator.OperatorAlert) { alerts = append(alerts, a) })
		e.vend.SetWalletMinor(49_999_999)
		e.o.SetWallet(e.vend, 50_000_000)
		h := e.o.VendingHealth(e.ctx)
		if !h.Paused {
			t.Fatal("wallet below ₦500,000 must pause vending")
		}
		e.later(5 * time.Minute)
		_ = e.o.VendingHealth(e.ctx)
		if len(alerts) == 0 {
			t.Fatal("operator alert must reach within 5 minutes")
		}
		if alerts[0].Code != orchestrator.AlertVendingWalletLow {
			t.Fatalf("code %s", alerts[0].Code)
		}
	})
}

func TestREQ009_QuoteExpiresAfterTenMinutes(t *testing.T) {
	if orchestrator.DefaultConfig().QuoteTTL != 10*time.Minute {
		t.Fatalf("QuoteTTL want 10m, got %s", orchestrator.DefaultConfig().QuoteTTL)
	}
	each(t, func(t *testing.T, e *env) {
		u := e.user(t, "u1")
		m := e.register(t, "u1", "45012345678")
		q, err := e.o.CreateQuote(e.ctx, u, m.ID, 500000, orchestrator.PrefToken)
		if err != nil {
			t.Fatal(err)
		}
		screen := orchestrator.QuoteConfirmation(q, m)
		var units, fee, total bool
		for _, line := range screen.Lines {
			switch line.Label {
			case uxcopy.QuoteLineEstimatedUnits:
				units = true
			case uxcopy.QuoteLineConvenienceFee:
				fee = true
			case uxcopy.QuoteLineTotal:
				total = true
			}
		}
		if !units || !fee || !total {
			t.Fatalf("quote screen missing labelled lines: %+v", screen.Lines)
		}
		e.later(10*time.Minute + time.Second)
		_, _, err = e.o.CreateTransaction(e.ctx, orchestrator.CreateRequest{CustomerID: u, QuoteID: q.ID})
		if !errors.Is(err, orchestrator.ErrQuoteExpired) {
			t.Fatalf("10m1s: %v", err)
		}
		if err.Error() != uxcopy.QuoteExpired {
			t.Fatalf("expiry copy %q", err.Error())
		}
	})
}

func TestREQ010_ForgedClientSuccessZeroVends(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.create(t, "u1", "45012345678", orchestrator.PrefToken)
		_, _ = e.o.HandlePaymentNotification(e.ctx, txn.PaymentProviderRef)
		if e.vend.Calls != 0 {
			t.Fatalf("forged success vended %d times", e.vend.Calls)
		}
		if err := e.pay.Complete(txn.PaymentProviderRef, true, 0); err != nil {
			t.Fatal(err)
		}
		got, err := e.o.HandlePaymentNotification(e.ctx, txn.PaymentProviderRef)
		if err != nil {
			t.Fatal(err)
		}
		if e.vend.Calls != 1 {
			t.Fatalf("verified exact amount: vend calls %d", e.vend.Calls)
		}
		if got.Payment != tx.PayConfirmed {
			t.Fatalf("payment %s", got.Payment)
		}
	})
}

func TestREQ011_TimeoutUnknownThenStatusQuery(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "45012349999", orchestrator.PrefToken)
		if txn.Vending != tx.VendUnknown {
			t.Fatalf("timeout must be UNKNOWN, got %s", txn.Vending)
		}
		calls := e.vend.Calls
		got, err := e.o.Resume(e.ctx, txn.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status() != tx.OverallCompleted {
			t.Fatalf("status %s", got.Status())
		}
		if e.vend.Calls != calls {
			t.Fatalf("second vend on existing record: %d extra", e.vend.Calls-calls)
		}
	})
}

func TestREQ012_IdempotentPurchase(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		u := e.user(t, "u1")
		m := e.register(t, "u1", "45012345678")
		q, err := e.o.CreateQuote(e.ctx, u, m.ID, 500000, orchestrator.PrefToken)
		if err != nil {
			t.Fatal(err)
		}
		req := orchestrator.CreateRequest{CustomerID: u, QuoteID: q.ID, IdempotencyKey: "idem-req012-abcdefgh", RequestHash: "h1"}
		t1, _, err := e.o.CreateTransaction(e.ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		t2, replayed, err := e.o.CreateTransaction(e.ctx, req)
		if err != nil || !replayed || t2.ID != t1.ID {
			t.Fatalf("replay %+v %v replayed=%v", t2, err, replayed)
		}
		if err := e.pay.Complete(t1.PaymentProviderRef, true, 0); err != nil {
			t.Fatal(err)
		}
		_, _ = e.o.HandlePaymentNotification(e.ctx, t1.PaymentProviderRef)
		_, _ = e.o.HandlePaymentNotification(e.ctx, t1.PaymentProviderRef)
		if e.vend.Calls != 1 {
			t.Fatalf("vend %d", e.vend.Calls)
		}
		if n := e.postings(t, t1.ID); n != 2 {
			t.Fatalf("ledger postings %d want 2 (payment+vend)", n)
		}
	})
}

func TestREQ013_RefundWithinFifteenMinutesOfDefiniteFailure(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "45012340000", orchestrator.PrefToken)
		if txn.Status() != tx.OverallRefunded {
			t.Fatalf("status %s", txn.Status())
		}
		if len(e.pay.Refunds) != 1 {
			t.Fatalf("refunds %+v", e.pay.Refunds)
		}
		unk := e.buy(t, "u2", "45012348888", orchestrator.PrefToken)
		if unk.Vending != tx.VendUnknown {
			t.Fatalf("UNKNOWN got %s", unk.Vending)
		}
		refunds := len(e.pay.Refunds)
		e.later(15 * time.Minute)
		_, _ = e.o.Resume(e.ctx, unk.ID)
		if len(e.pay.Refunds) != refunds {
			t.Fatal("UNKNOWN must not refund")
		}
	})
}

func TestREQ014_HeldForReviewZeroVends(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.create(t, "u1", "45012345678", orchestrator.PrefToken)
		if err := e.pay.Complete(txn.PaymentProviderRef, true, 499_900); err != nil {
			t.Fatal(err)
		}
		_, err := e.o.HandlePaymentNotification(e.ctx, txn.PaymentProviderRef)
		if !errors.Is(err, orchestrator.ErrPaymentMismatch) || e.vend.Calls != 0 {
			t.Fatalf("err %v vends %d", err, e.vend.Calls)
		}
		got := e.get(t, txn.ID)
		row := orchestrator.TxnRows([]*tx.Transaction{got})[0]
		if row.StatusLabel != uxcopy.HeldForReview {
			t.Fatalf("operator status %q", row.StatusLabel)
		}
	})
}

func TestREQ015_CrashRecoveryNoDuplicates(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		e.hp.afterVerify = func() { e.st.arm(2); e.hp.afterVerify = nil }
		txn := e.create(t, "u1", "45012345678", orchestrator.PrefToken)
		if err := e.pay.Complete(txn.PaymentProviderRef, true, 0); err != nil {
			t.Fatal(err)
		}
		_, err := e.o.HandlePaymentNotification(e.ctx, txn.PaymentProviderRef)
		if !errors.Is(err, errCrash) {
			t.Fatalf("want crash, got %v", err)
		}
		e.later(5 * time.Minute)
		if _, _, err := e.o.ResumeDue(e.ctx); err != nil {
			t.Fatal(err)
		}
		got := e.get(t, txn.ID)
		if got.Status() != tx.OverallCompleted {
			t.Fatalf("status %s", got.Status())
		}
		if e.vend.Calls != 1 {
			t.Fatalf("duplicate vend %d", e.vend.Calls)
		}
		e.assertBalanced(t)
	})
}

func TestREQ016_ThreeStatusLabels(t *testing.T) {
	txn := &tx.Transaction{
		Payment:        tx.PayConfirmed,
		Vending:        tx.VendPending,
		Delivery:       tx.DelNotStarted,
		DeliveryMethod: tx.MethodToken,
	}
	lines := orchestrator.BuyerStatusLines(txn)
	got := map[string]string{}
	for _, line := range lines {
		got[line.Label] = line.Value
	}
	if uxcopy.BuyerStatus(uxcopy.PaymentLabel, got[uxcopy.PaymentLabel]) != "Payment: confirmed" {
		t.Fatalf("Payment: %q", got[uxcopy.PaymentLabel])
	}
	if uxcopy.BuyerStatus(uxcopy.TokenLabel, got[uxcopy.TokenLabel]) != "Token: being issued" {
		t.Fatalf("Token: %q", got[uxcopy.TokenLabel])
	}
	if uxcopy.BuyerStatus(uxcopy.DeliveryLabel, got[uxcopy.DeliveryLabel]) != "Delivery: waiting" {
		t.Fatalf("Delivery: %q", got[uxcopy.DeliveryLabel])
	}
}

func TestREQ018_EmptyTokenUnknownAndAlert(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		var alerts []orchestrator.OperatorAlert
		e.o.SetOperatorAlerter(func(a orchestrator.OperatorAlert) { alerts = append(alerts, a) })
		e.hv.rewrite = func(r providers.VendResult) providers.VendResult {
			if r.Status == providers.VendSucceeded {
				r.Token = ""
			}
			return r
		}
		txn := e.buy(t, "u1", "45012345678", orchestrator.PrefToken)
		if txn.Vending != tx.VendUnknown {
			t.Fatalf("empty token must be UNKNOWN, got %s", txn.Vending)
		}
		if txn.Status() == tx.OverallCompleted {
			t.Fatal("must not complete without a token")
		}
		found := false
		for _, a := range alerts {
			if a.Code == orchestrator.AlertEmptyToken {
				found = true
			}
		}
		if !found {
			t.Fatalf("operator alert missing: %+v", alerts)
		}
	})
}

func TestREQ030_BuyForSomeoneElsesSavedMeter(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		owner := e.user(t, "owner")
		buyer := e.user(t, "buyer")
		if _, err := e.o.Meters.Register(e.ctx, owner, "45012345678", "IKEDC", "Mama"); err != nil {
			t.Fatal(err)
		}
		bm, err := e.o.Meters.Register(e.ctx, buyer, "45012345678", "IKEDC", "Mama's meter")
		if err != nil {
			t.Fatal(err)
		}
		q, err := e.o.CreateQuote(e.ctx, buyer, bm.ID, 500000, orchestrator.PrefToken)
		if err != nil {
			t.Fatal(err)
		}
		txn, _, err := e.o.CreateTransaction(e.ctx, orchestrator.CreateRequest{CustomerID: buyer, QuoteID: q.ID})
		if err != nil {
			t.Fatal(err)
		}
		if err := e.pay.Complete(txn.PaymentProviderRef, true, 0); err != nil {
			t.Fatal(err)
		}
		got, err := e.o.HandlePaymentNotification(e.ctx, txn.PaymentProviderRef)
		if err != nil {
			t.Fatal(err)
		}
		tok, _, err := e.o.Token(e.ctx, buyer, got.ID)
		if err != nil || tok == "" {
			t.Fatalf("token for buyer: %q %v", tok, err)
		}
	})
}

func TestREQ056_LogsContainNoPII(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		const meter = "45012345678"
		txn := e.buy(t, "u1", meter, orchestrator.PrefToken)
		tok, _, err := e.o.Token(e.ctx, e.user(t, "u1"), txn.ID)
		if err != nil {
			t.Fatal(err)
		}
		evs, err := e.st.Repos().Outbox().ForAggregate(e.ctx, txn.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, ev := range evs {
			raw, _ := json.Marshal(ev)
			s := string(raw)
			for _, secret := range []string{tok, meter} {
				if secret != "" && strings.Contains(s, secret) {
					t.Fatalf("outbox leaked %q: %s", secret, s)
				}
			}
		}
	})
}

func TestREQ063_WebhookIsPromptOnly(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "71012345678", orchestrator.PrefAuto)
		if txn.Delivery != tx.DelAccepted {
			t.Fatalf("delivery %s", txn.Delivery)
		}
		got, err := e.o.HandleRemoteCreditNotification(e.ctx, "credit:"+txn.ID.String())
		if err != nil {
			t.Fatal(err)
		}
		if got.Delivery == tx.DelConfirmed {
			t.Fatal("webhook must not mark delivered while status is ACCEPTED")
		}
	})
}

func TestREQ064_DeliveredOnlyOnConfirmed(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "71012345678", orchestrator.PrefAuto)
		if txn.Delivery == tx.DelConfirmed {
			t.Fatal("ACCEPTED is not delivered")
		}
		e.remote.Settle()
		got, err := e.o.Resume(e.ctx, txn.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Delivery != tx.DelConfirmed {
			t.Fatalf("CONFIRMED got %s", got.Delivery)
		}
	})
}

func TestREQ071_PilotAllowList(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		uid := e.user(t, "ada")
		tokenMeter := e.register(t, "ada", "45011118881")
		remoteMeter := e.register(t, "ada", "71011118881")
		e.o.SetPilot(true, 0, 0)
		if _, err := e.o.IssueQuote(e.ctx, orchestrator.QuoteSpec{
			CustomerID: uid, MeterID: tokenMeter.ID, AmountMinor: 500000, Pref: orchestrator.PrefToken,
		}); !errors.Is(err, orchestrator.ErrServicePaused) {
			t.Fatalf("unlisted: %v", err)
		}
		actor := audit.Actor{UserID: e.user(t, "pilot-admin"), Type: audit.ActorOperator, Reason: "pilot allow-list"}
		if err := e.o.AddPilotEntry(e.ctx, actor, pilot.Entry{Kind: pilot.KindUser, Value: uid}); err != nil {
			t.Fatal(err)
		}
		if err := e.o.AddPilotEntry(e.ctx, actor, pilot.Entry{Kind: pilot.KindMeter, Value: remoteMeter.ID.String()}); err != nil {
			t.Fatal(err)
		}
		q, err := e.o.IssueQuote(e.ctx, orchestrator.QuoteSpec{
			CustomerID: uid, MeterID: remoteMeter.ID, AmountMinor: 500000, Pref: orchestrator.PrefAuto,
		})
		if err != nil {
			t.Fatal(err)
		}
		if q.DeliveryMethod != tx.MethodRemote {
			t.Fatalf("listed remote meter delivery %s", q.DeliveryMethod)
		}
	})
}

func TestREQ054_PauseServiceAuditsEvent(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		actor := audit.Actor{UserID: e.user(t, "pilot-admin"), Type: audit.ActorOperator, Reason: "disco float incident"}
		if err := e.o.PauseService(e.ctx, actor); err != nil {
			t.Fatal(err)
		}
		evs, err := e.st.Repos().Audit().Recent(e.ctx, 20)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, ev := range evs {
			if ev.Action == "pilot.service.pause" {
				found = true
			}
		}
		if !found {
			t.Fatalf("pause audit missing: %+v", evs)
		}
	})
}
