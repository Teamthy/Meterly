package uxcopy

import "testing"

func TestREQCopyCatalogue(t *testing.T) {
	if MeterNotFound != "We could not find this meter. Check the number and try again." {
		t.Fatalf("REQ-008: %q", MeterNotFound)
	}
	if QuoteExpired != "This quote has expired. Please get a new quote." {
		t.Fatalf("REQ-009: %q", QuoteExpired)
	}
	if HeldForReview != "Held for review" {
		t.Fatalf("REQ-014: %q", HeldForReview)
	}
	got := BuyerStatus(PaymentLabel, PaymentConfirmed)
	if got != "Payment: confirmed" {
		t.Fatalf("REQ-016: %q", got)
	}
	if BuyerStatus(TokenLabel, TokenBeingIssued) != "Token: being issued" {
		t.Fatal("REQ-016 token")
	}
	if BuyerStatus(DeliveryLabel, DeliveryWaiting) != "Delivery: waiting" {
		t.Fatal("REQ-016 delivery")
	}
}
