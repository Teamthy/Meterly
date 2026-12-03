package orchestrator_test

import (
	"errors"
	"testing"
	"time"

	"github.com/teamthy/meterly/internal/audit"
	"github.com/teamthy/meterly/internal/orchestrator"
	tx "github.com/teamthy/meterly/internal/transactions"
)

func TestREQ061_CreditExhaustionRaisesOperatorAlert(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		var alerts []orchestrator.OperatorAlert
		e.o.SetOperatorAlerter(func(a orchestrator.OperatorAlert) { alerts = append(alerts, a) })
		txn := e.buy(t, "u1", "71012345678", orchestrator.PrefRemote)
		if txn.Delivery != tx.DelAccepted {
			t.Fatalf("delivery %s", txn.Delivery)
		}
		for i := 0; i < 40; i++ {
			e.later(time.Hour)
			if _, _, err := e.o.ResumeDue(e.ctx); err != nil {
				t.Fatal(err)
			}
		}
		got := e.get(t, txn.ID)
		if got.Status() != tx.OverallManualReview {
			t.Fatalf("got %s (%q)", got.Status(), got.ReviewReason)
		}
		found := false
		for _, a := range alerts {
			if a.Code == orchestrator.AlertRemoteCreditExhausted && a.TransactionID == txn.ID {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing REMOTE_CREDIT_EXHAUSTED: %+v", alerts)
		}
	})
}

func TestREQ065_FallbackFailedSameTokenNoSecondVend(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "76012345678", orchestrator.PrefRemote)
		e.remote.FailPending()
		txn, _ = e.o.Resume(e.ctx, txn.ID)
		if txn.Delivery != tx.DelFailed {
			t.Fatalf("delivery %s", txn.Delivery)
		}
		want, _, err := e.o.RevealToken(e.ctx, txn.ID, audit.Actor{UserID: e.user(t, "ops"), Type: audit.ActorOperator, Reason: "compare token"})
		if err != nil || want == "" {
			t.Fatalf("reveal: %v", err)
		}
		calls := e.vend.Calls
		txn, err = e.o.FallbackToToken(e.ctx, txn.ID, audit.Actor{UserID: e.user(t, "ops"), Type: audit.ActorOperator, Reason: "partner status FAILED"})
		if err != nil || txn.Status() != tx.OverallCompleted || txn.DeliveryMethod != tx.MethodToken {
			t.Fatalf("fallback: %+v %v", txn, err)
		}
		if e.vend.Calls != calls {
			t.Fatalf("second vend: %d extra", e.vend.Calls-calls)
		}
		got, _, err := e.o.Token(e.ctx, e.user(t, "u1"), txn.ID)
		if err != nil || got != want {
			t.Fatalf("buyer token %q want %q err %v", got, want, err)
		}
	})
}

func TestREQ065_FallbackNotFoundSameTokenNoSecondVend(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "71012345678", orchestrator.PrefRemote)
		want, _, err := e.o.RevealToken(e.ctx, txn.ID, audit.Actor{UserID: e.user(t, "ops"), Type: audit.ActorOperator, Reason: "compare token"})
		if err != nil {
			t.Fatal(err)
		}
		e.remote.Drop("credit:" + txn.ID.String())
		txn, err = e.o.Resume(e.ctx, txn.ID)
		if err != nil || txn.Status() != tx.OverallManualReview {
			t.Fatalf("lost record: %+v %v", txn, err)
		}
		calls := e.vend.Calls
		txn, err = e.o.FallbackToToken(e.ctx, txn.ID, audit.Actor{UserID: e.user(t, "ops"), Type: audit.ActorOperator, Reason: "partner status NOT_FOUND"})
		if err != nil || txn.DeliveryMethod != tx.MethodToken || txn.Status() != tx.OverallCompleted {
			t.Fatalf("fallback: %+v %v", txn, err)
		}
		if e.vend.Calls != calls {
			t.Fatalf("second vend: %d extra", e.vend.Calls-calls)
		}
		got, _, err := e.o.Token(e.ctx, e.user(t, "u1"), txn.ID)
		if err != nil || got != want {
			t.Fatalf("buyer token %q want %q err %v", got, want, err)
		}
	})
}

func TestREQ065_FallbackRequiresReason(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "76012345678", orchestrator.PrefRemote)
		e.remote.FailPending()
		txn, _ = e.o.Resume(e.ctx, txn.ID)
		_, err := e.o.FallbackToToken(e.ctx, txn.ID, audit.Actor{UserID: e.user(t, "ops"), Type: audit.ActorOperator})
		if !errors.Is(err, orchestrator.ErrReasonRequired) {
			t.Fatalf("want ErrReasonRequired, got %v", err)
		}
	})
}

func TestREQ065_FallbackRefusedWhenConfirmed(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "71012345678", orchestrator.PrefRemote)
		e.remote.Settle()
		txn, err := e.o.Resume(e.ctx, txn.ID)
		if err != nil || txn.Delivery != tx.DelConfirmed {
			t.Fatalf("confirmed: %+v %v", txn, err)
		}
		_, err = e.o.FallbackToToken(e.ctx, txn.ID, audit.Actor{UserID: e.user(t, "ops"), Type: audit.ActorOperator, Reason: "customer asked"})
		if !errors.Is(err, tx.ErrInvalidTransition) {
			t.Fatalf("confirmed fallback: %v", err)
		}
		if e.vend.Calls != 1 {
			t.Fatalf("vend calls %d", e.vend.Calls)
		}
	})
}

func TestREQ063_WebhookClaimingConfirmedStillWaits(t *testing.T) {
	each(t, func(t *testing.T, e *env) {
		txn := e.buy(t, "u1", "71012345678", orchestrator.PrefAuto)
		got, err := e.o.HandleRemoteCreditNotification(e.ctx, "credit:"+txn.ID.String())
		if err != nil {
			t.Fatal(err)
		}
		if got.Delivery != tx.DelAccepted {
			t.Fatalf("webhook must not confirm while HES status is ACCEPTED, got %s", got.Delivery)
		}
	})
}
