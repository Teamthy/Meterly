// Package uxcopy holds buyer- and operator-facing strings that requirements
// treat as acceptance criteria. HTTP handlers, screens and tests share these
// constants so the wording cannot drift.
package uxcopy

const (
	// REQ-008
	MeterNotFound = "We could not find this meter. Check the number and try again."

	// REQ-009
	QuoteExpired = "This quote has expired. Please get a new quote."

	QuoteLineEstimatedUnits = "Estimated units"
	QuoteLineConvenienceFee = "Convenience fee"
	QuoteLineTotal          = "Total"

	// REQ-014
	HeldForReview = "Held for review"

	// REQ-016
	PaymentLabel  = "Payment"
	TokenLabel    = "Token"
	DeliveryLabel = "Delivery"

	PaymentConfirmed = "confirmed"
	TokenBeingIssued = "being issued"
	DeliveryWaiting  = "waiting"

	// REQ-036 (R4 wording; defined here so V0 tests can pin the catalogue)
	PaymentConfirmedUnitsWaiting = "Your payment is confirmed and your units are waiting."

	// REQ-054 (R4 wording)
	PurchasesPaused = "Purchases are paused. Please try again later."

	// REQ-029 (R4 wording)
	SavedMeterLimit = "You can save up to 3 meters during this test."

	// REQ-024 (R3 wording)
	AddSecondDevice = "Add a second device so you can still sign in if you lose this one"
)

// BuyerStatus formats "Payment: confirmed" as the purchase screen shows it.
func BuyerStatus(label, value string) string {
	return label + ": " + value
}
