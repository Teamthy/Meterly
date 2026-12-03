package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/teamthy/meterly/internal/auth"
	"github.com/teamthy/meterly/internal/httpapi"
	"github.com/teamthy/meterly/internal/orchestrator"
	"github.com/teamthy/meterly/internal/providers/mock"
	"github.com/teamthy/meterly/internal/registry"
	"github.com/teamthy/meterly/internal/secure"
	"github.com/teamthy/meterly/internal/store"
	"github.com/teamthy/meterly/internal/store/memstore"
	"github.com/teamthy/meterly/internal/uxcopy"
)

func TestREQ008_UnknownMeterCopy(t *testing.T) {
	e := newReqHTTP(t)
	code, body := e.c.do("POST", "/v1/meters/validate", "ada", map[string]any{
		"meter_number": "45012345678", "disco_code": "IKEDC",
	}, nil)
	if code != 200 {
		t.Fatalf("valid meter %d %v", code, body)
	}
	if body["customer_name"] == "" || body["disco"] != "IKEDC" {
		t.Fatalf("account name and DisCo missing: %v", body)
	}
	code, body = e.c.do("POST", "/v1/meters", "ada", map[string]any{
		"meter_number": "000011112222", "disco_code": "IKEDC",
	}, nil)
	if code != 422 {
		t.Fatalf("status %d %v", code, body)
	}
	msg, _ := body["error"].(map[string]any)["message"].(string)
	if msg != uxcopy.MeterNotFound {
		t.Fatalf("copy %q", msg)
	}
}

func TestREQ010_UnsignedWebhookDoesNotVend(t *testing.T) {
	e := newReqHTTP(t)
	_, m := e.c.do("POST", "/v1/meters", "ada", map[string]any{"meter_number": "45012345678", "disco_code": "IKEDC"}, nil)
	_, q := e.c.do("POST", "/v1/electricity/quotes", "ada", map[string]any{"meter_id": m["meter_id"], "amount_minor": 500000, "currency": "NGN"}, nil)
	_, txn := e.c.do("POST", "/v1/electricity/transactions", "ada", map[string]any{"quote_id": q["quote_id"], "email": "ada@example.com"},
		map[string]string{"Idempotency-Key": "req017-unsigned-abcdefgh"})
	url := txn["checkout_url"].(string)
	ref := url[strings.LastIndex(url, "/")+1:]
	_ = e.pay.Complete(ref, true, 0)

	payload, _ := json.Marshal(map[string]any{"reference": ref})
	req, _ := http.NewRequest("POST", e.c.srv.URL+"/v1/payments/webhooks/mockpay", bytes.NewReader(payload))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("unsigned webhook %d", res.StatusCode)
	}
	if e.vend.Calls != 0 {
		t.Fatalf("unsigned webhook vended %d", e.vend.Calls)
	}
}

func TestREQ025_SelfRegistrationForbiddenOnOperator(t *testing.T) {
	eachStore(t, func(t *testing.T, st store.Store) {
		e := newAdminEnv(t, st, httpapi.Limits{})
		id := e.underpaid(t)
		reason := map[string]any{"reason": "please refund"}
		if code, _ := e.c.do("GET", "/v1/admin/console", "ada", nil, nil); code != 403 {
			t.Fatalf("customer console %d", code)
		}
		if code, _ := e.c.do("POST", "/v1/admin/transactions/"+id+"/refund", "ada", reason, nil); code != 403 {
			t.Fatalf("customer refund %d", code)
		}
		if code, _ := e.c.do("POST", "/v1/admin/transactions/"+id+"/refund", "operator:ola", reason, nil); code != 403 {
			t.Fatalf("operator refund %d", code)
		}
		code, got := e.c.do("POST", "/v1/admin/transactions/"+id+"/refund", "admin:bo", reason, nil)
		if code != 200 || got["status"] != "REFUNDED" {
			t.Fatalf("admin refund %d %v", code, got)
		}
	})
}

func TestREQ026_HouseholdMemberCannotManageMeters(t *testing.T) {
	e := newReqHTTP(t)
	e.s.O.SetOwnershipNameMatch(true)
	nameHdr := map[string]string{"X-Dev-Display-Name": "TEST CUSTOMER 5678"}
	code, m := e.c.do("POST", "/v1/meters", "ada", map[string]any{"meter_number": "45012345678", "disco_code": "IKEDC"}, nil)
	if code != 201 {
		t.Fatalf("meter %d %v", code, m)
	}
	meterID := m["meter_id"].(string)
	if code, body := e.c.do("POST", "/v1/meters/"+meterID+"/ownership/verify", "ada", map[string]any{}, nameHdr); code != 201 {
		t.Fatalf("verify %d %v", code, body)
	}
	code, hh := e.c.do("POST", "/v1/households", "ada", map[string]any{"name": "Ada house"}, nameHdr)
	if code != 201 {
		t.Fatalf("household %d %v", code, hh)
	}
	hid := hh["household_id"].(string)
	if code, body := e.c.do("POST", "/v1/households/"+hid+"/meters", "ada", map[string]any{"meter_id": meterID}, nameHdr); code != 201 {
		t.Fatalf("attach %d %v", code, body)
	}
	if code, _ := e.c.do("GET", "/v1/meters", "bob", nil, nil); code != 200 {
		t.Fatal("bob exists")
	}
	code, mem := e.c.do("POST", "/v1/households/"+hid+"/members", "ada", map[string]any{"external_id": "bob", "role": "MEMBER"}, nameHdr)
	if code != 201 {
		t.Fatalf("invite %d %v", code, mem)
	}
	if code, body := e.c.do("POST", "/v1/households/"+hid+"/members/me/accept", "bob", map[string]any{}, nil); code != 200 {
		t.Fatalf("accept %d %v", code, body)
	}
	code, body := e.c.do("POST", "/v1/households/"+hid+"/meters", "bob", map[string]any{"meter_id": meterID}, nameHdr)
	if code != 403 {
		t.Fatalf("member manage %d %v", code, body)
	}
}

func TestREQ027_SavedCardOwnedByAccount(t *testing.T) {
	e := newReqHTTP(t)
	code, list := e.c.do("GET", "/v1/me/payment-methods", "bob", nil, nil)
	if code != 200 {
		t.Fatalf("bob list %d %v", code, list)
	}
	if data, _ := list["payment_methods"].([]any); len(data) != 0 {
		t.Fatalf("bob must not see another account's cards: %v", list)
	}
}

func TestREQ033_TokenOnlyToPayer(t *testing.T) {
	e := newReqHTTP(t)
	_, m := e.c.do("POST", "/v1/meters", "ada", map[string]any{"meter_number": "45012345678", "disco_code": "IKEDC"}, nil)
	_, q := e.c.do("POST", "/v1/electricity/quotes", "ada", map[string]any{"meter_id": m["meter_id"], "amount_minor": 500000, "currency": "NGN"}, nil)
	_, txn := e.c.do("POST", "/v1/electricity/transactions", "ada", map[string]any{"quote_id": q["quote_id"], "email": "ada@example.com"},
		map[string]string{"Idempotency-Key": "req033-token-payer-abcdefgh"})
	url := txn["checkout_url"].(string)
	ref := url[strings.LastIndex(url, "/")+1:]
	_ = e.pay.Complete(ref, true, 0)
	e.c.do("POST", "/v1/payments/webhooks/mockpay", "", map[string]any{"reference": ref}, map[string]string{"X-Mock-Signature": "dev-signature"})
	id := txn["transaction_id"].(string)
	code, _ := e.c.do("GET", "/v1/electricity/transactions/"+id+"/token", "bob", nil, nil)
	if code != 403 && code != 404 {
		t.Fatalf("other account token %d", code)
	}
}

func TestREQ035_PayForMeDisabledIs404(t *testing.T) {
	e := newReqHTTP(t)
	code, body := e.c.do("POST", "/v1/payment-requests", "ada", map[string]any{"amount_minor": 500000, "currency": "NGN"}, nil)
	if code != 404 {
		t.Fatalf("create %d %v", code, body)
	}
	if body["error"].(map[string]any)["code"] != "FEATURE_DISABLED" {
		t.Fatalf("error %v", body)
	}
	code, body = e.c.do("GET", "/v1/public/pay/ABCDEFGH", "", nil, nil)
	if code != 404 {
		t.Fatalf("public %d %v", code, body)
	}
	if body["error"].(map[string]any)["code"] != "FEATURE_DISABLED" {
		t.Fatalf("public error %v", body)
	}
}

func TestREQ050_DataExportRequiresStepUp(t *testing.T) {
	TestDataExportRequiresStepUp(t)
}

func TestREQ053_AuditAppendOnlyViaAPI(t *testing.T) {
	eachStore(t, func(t *testing.T, st store.Store) {
		e := newAdminEnv(t, st, httpapi.Limits{})
		id := e.underpaid(t)
		reason := map[string]any{"reason": "customer underpaid, ticket 77"}
		if code, _ := e.c.do("POST", "/v1/admin/transactions/"+id+"/refund", "admin:bo", reason, nil); code != 200 {
			t.Fatal("refund")
		}
		_, d := e.c.do("GET", "/v1/admin/transactions/"+id, "operator:ola", nil, nil)
		first := len(d["audit"].([]any))
		if first == 0 {
			t.Fatal("expected audit row")
		}
		if code, _ := e.c.do("POST", "/v1/admin/transactions/"+id+"/refund", "admin:bo", reason, nil); code != 409 {
			t.Fatal("second refund")
		}
		_, d = e.c.do("GET", "/v1/admin/transactions/"+id, "operator:ola", nil, nil)
		if len(d["audit"].([]any)) < first {
			t.Fatal("audit rows disappeared")
		}
		inv := d["investigation"].(map[string]any)
		want := map[string]bool{
			"Reconcile": true, "Fallback to token": true, "Audited token reveal": true,
			"Requeue": true, "Operator refund": true,
		}
		for _, a := range inv["actions"].([]any) {
			am := a.(map[string]any)
			delete(want, am["label"].(string))
		}
		if len(want) > 0 {
			t.Fatalf("missing actions %v in %v", want, inv["actions"])
		}
	})
}

func TestUnsignedRemoteCreditWebhookRejected(t *testing.T) {
	e := newReqHTTP(t)
	code, body := e.c.do("POST", "/v1/webhooks/remote-credit", "", map[string]any{"idempotency_key": "credit:x"}, nil)
	if code != 401 {
		t.Fatalf("unsigned remote webhook %d %v", code, body)
	}
}

func TestREQ067_OldRemoteCreditWebhookPath404(t *testing.T) {
	e := newReqHTTP(t)
	for _, path := range []string{
		"/v1/webhooks/remote-credit/heshttp",
		"/v1/webhooks/remote-credit/mockhes",
	} {
		code, _ := e.c.do("POST", path, "", map[string]any{"idempotency_key": "credit:x"}, map[string]string{"X-Mock-Signature": "dev-signature"})
		if code != 404 {
			t.Fatalf("%s returned %d, want 404", path, code)
		}
	}
}

type reqHTTP struct {
	c    client
	s    *httpapi.Server
	pay  *mock.Payments
	vend *mock.Vending
}

func newReqHTTP(t *testing.T) *reqHTTP {
	t.Helper()
	st := memstore.New()
	box, _ := secure.NewBox(secure.RandomKey(32), secure.RandomKey(32), "t1")
	pay, vend, remote := mock.NewPayments(), mock.NewVending(), mock.NewRemoteCredit()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	o := orchestrator.New(orchestrator.DefaultConfig(), st, registry.New(st, box, vend, remote), box, pay, vend, remote, log)
	s := &httpapi.Server{
		O: o, Auth: auth.DevAuth{}, Payments: pay, Remote: remote, Log: log,
		Dev: true, DevPay: pay, DevRemote: remote, PayForMeDisabled: true,
	}
	srv := httptest.NewServer(s.Routes())
	t.Cleanup(srv.Close)
	return &reqHTTP{c: client{t, srv}, s: s, pay: pay, vend: vend}
}
