// Package hestest is a stateful fake of Meterly's HES gateway contract v1.1.
// It is not a Hexing/Conlog/Mojec simulator. It enforces canonical HMAC
// signing (including GET /credit), the 300s replay window, and supports
// fault injection for lost acknowledgements and HTTP status codes.
package hestest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/teamthy/meterly/internal/providers/heshttp"
)

type record struct {
	ProviderRef string
	Status      string
	FailureCode string
	Meter       string
	At          time.Time
}

type Fake struct {
	*httptest.Server
	Secret string // Meterly → partner (outbound) secret used to verify requests

	mu         sync.Mutex
	byKey      map[string]*record
	eligible   map[string]bool
	Calls      int
	CreditN    int
	StatusN    int
	replay     *heshttp.MemoryReplay
	now        func() time.Time
	creditHTTP []int
	loseNext   bool
}

func New(outboundSecret string) *Fake {
	f := &Fake{
		Secret:   outboundSecret,
		byKey:    map[string]*record{},
		eligible: map[string]bool{},
		replay:   heshttp.NewMemoryReplay(),
	}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	return f
}

func (f *Fake) Allow(meter string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.eligible[meter] = true
}

func (f *Fake) Settle() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, rec := range f.byKey {
		if rec.Status == "ACCEPTED" {
			rec.Status = "CONFIRMED"
			rec.At = time.Now().UTC()
		}
	}
}

func (f *Fake) FailPending() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, rec := range f.byKey {
		if rec.Status == "ACCEPTED" {
			rec.Status = "FAILED"
			rec.FailureCode = "METER_REJECTED"
			rec.At = time.Now().UTC()
		}
	}
}

func (f *Fake) Has(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.byKey[key]
	return ok
}

func (f *Fake) Stored() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.byKey)
}

// QueueCreditHTTP makes the next POST /credit return that status without
// storing a command (used for 400/422/408/429/5xx matrices).
func (f *Fake) QueueCreditHTTP(code int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.creditHTTP = append(f.creditHTTP, code)
}

// LoseNextAck stores the credit then replies HTTP 500 (lost acknowledgement).
func (f *Fake) LoseNextAck() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.loseNext = true
}

func (f *Fake) SetNow(now func() time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = now
}

func (f *Fake) clock() time.Time {
	if f.now != nil {
		return f.now()
	}
	return time.Now()
}

func (f *Fake) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.Calls++
	f.mu.Unlock()

	body, ok := f.verify(w, r)
	if !ok {
		return
	}

	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/eligibility":
		f.eligibility(w, body)
	case r.Method == http.MethodPost && r.URL.Path == "/credit":
		f.mu.Lock()
		f.CreditN++
		f.mu.Unlock()
		f.credit(w, body)
	case r.Method == http.MethodGet && r.URL.Path == "/credit":
		f.mu.Lock()
		f.StatusN++
		f.mu.Unlock()
		f.status(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (f *Fake) eligibility(w http.ResponseWriter, body []byte) {
	var req struct {
		MeterNumber string `json:"meter_number"`
	}
	if json.Unmarshal(body, &req) != nil {
		http.Error(w, "bad json", 400)
		return
	}
	okEl := f.isEligible(req.MeterNumber)
	writeJSON(w, 200, map[string]any{"eligible": okEl, "reachable": okEl})
}

func (f *Fake) credit(w http.ResponseWriter, body []byte) {
	f.mu.Lock()
	if len(f.creditHTTP) > 0 {
		code := f.creditHTTP[0]
		f.creditHTTP = f.creditHTTP[1:]
		f.mu.Unlock()
		http.Error(w, "fault", code)
		return
	}
	f.mu.Unlock()

	var req struct {
		MeterNumber    string `json:"meter_number"`
		IdempotencyKey string `json:"idempotency_key"`
		Token          string `json:"token"`
	}
	if json.Unmarshal(body, &req) != nil || req.IdempotencyKey == "" {
		http.Error(w, "bad json", 400)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if rec, exists := f.byKey[req.IdempotencyKey]; exists {
		writeJSON(w, http.StatusConflict, creditBody(rec))
		return
	}
	if !eligibleLocked(f, req.MeterNumber) {
		writeJSON(w, 200, map[string]any{"status": "FAILED", "failure_code": "NOT_ELIGIBLE"})
		return
	}
	rec := &record{
		ProviderRef: "hh_" + uuid.NewString()[:12],
		Status:      "ACCEPTED",
		Meter:       req.MeterNumber,
		At:          time.Now().UTC(),
	}
	f.byKey[req.IdempotencyKey] = rec
	lose := f.loseNext || strings.HasPrefix(req.MeterNumber, "77")
	f.loseNext = false
	if lose {
		rec.Status = "CONFIRMED"
		writeJSON(w, 500, map[string]any{"status": "CONFIRMED"})
		return
	}
	writeJSON(w, 200, creditBody(rec))
}

func (f *Fake) status(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("idempotency_key")
	f.mu.Lock()
	defer f.mu.Unlock()
	rec, ok := f.byKey[key]
	if !ok {
		writeJSON(w, 200, map[string]any{"status": "NOT_FOUND"})
		return
	}
	writeJSON(w, 200, creditBody(rec))
}

func (f *Fake) isEligible(meter string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return eligibleLocked(f, meter)
}

func eligibleLocked(f *Fake, meter string) bool {
	if f.eligible[meter] {
		return true
	}
	return strings.HasPrefix(meter, "7")
}

func (f *Fake) verify(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "read", 400)
		return nil, false
	}
	path := r.URL.EscapedPath()
	if path == "" {
		path = r.URL.Path
	}
	ts := r.Header.Get(heshttp.TimestampHeader)
	sig := r.Header.Get(heshttp.SignatureHeader)
	if !heshttp.Verify(f.Secret, r.Method, path, r.URL.RawQuery, ts, sig, raw, f.clock(), heshttp.ReplayWindow) {
		http.Error(w, "sig", http.StatusUnauthorized)
		return nil, false
	}
	if f.replay != nil && f.replay.Remember(strings.TrimSpace(sig), heshttp.ReplayWindow) {
		http.Error(w, "replay", http.StatusUnauthorized)
		return nil, false
	}
	return raw, true
}

func creditBody(rec *record) map[string]any {
	return map[string]any{
		"provider_ref": rec.ProviderRef,
		"status":       rec.Status,
		"failure_code": rec.FailureCode,
		"at":           rec.At.UTC().Format(time.RFC3339),
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
