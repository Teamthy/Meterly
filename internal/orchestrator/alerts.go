package orchestrator

import (
	"github.com/google/uuid"
)

const (
	AlertVendingWalletLow      = "VENDING_WALLET_LOW"
	AlertEmptyToken            = "EMPTY_TOKEN"
	AlertRemoteCreditExhausted = "REMOTE_CREDIT_EXHAUSTED"
)

// OperatorAlert is an ops notification. It never includes tokens, meter
// numbers, phone numbers or email addresses.
type OperatorAlert struct {
	Code          string
	Detail        string
	TransactionID uuid.UUID
}

// SetOperatorAlerter registers the sink that receives operator alerts
// (REQ-005, REQ-018, REQ-061). Nil discards them after a structured log line.
func (o *Orchestrator) SetOperatorAlerter(fn func(OperatorAlert)) {
	if o == nil {
		return
	}
	o.alertFn = fn
}

func (o *Orchestrator) alert(a OperatorAlert) {
	if o == nil {
		return
	}
	if o.log != nil {
		o.log.Warn("operator alert", "code", a.Code)
	}
	if o.alertFn != nil {
		o.alertFn(a)
	}
}
