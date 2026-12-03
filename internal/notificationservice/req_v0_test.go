package notificationservice_test

import "testing"

// Gift SMS is REQ-031 (gap P). Kept as a named regression of the exact body.
func TestGiftSMSExactFormatRegression(t *testing.T) {
	TestGiftSMSRequiresAllThreeConditionsAndExactFormat(t)
}
