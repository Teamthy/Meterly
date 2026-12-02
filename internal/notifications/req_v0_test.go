package notifications

import "testing"

func TestREQ037_DefaultPreferencesWhatsAppOff(t *testing.T) {
	p := DefaultPreferences()
	if !p.SMS || !p.Email || p.WhatsApp {
		t.Fatalf("defaults %+v", p)
	}
}
