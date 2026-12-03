package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

const hexKey = "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"

func TestDevDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil {
		t.Fatal(err)
	}
	if !c.RunWorker || c.DatabaseURL != "" || c.HTTPAddr != ":8080" || c.Orchestrator.PaymentExpiry != 2*time.Hour {
		t.Fatalf("%+v", c)
	}
	if !c.FeaturePayForMe || c.PublicBaseURL != "https://meterly.ng" {
		t.Fatalf("unexpected M7 dev defaults: FeaturePayForMe=%v PublicBaseURL=%q", c.FeaturePayForMe, c.PublicBaseURL)
	}
	if !c.FeatureSupport {
		t.Fatal("FEATURE_SUPPORT must default to true")
	}
	if !c.FeatureRiskEngine {
		t.Fatal("FEATURE_RISK_ENGINE must default to true in MODE=dev")
	}
	if c.PilotMode || c.ServicePaused {
		t.Fatal("PILOT_MODE and SERVICE_PAUSED must default off")
	}
}

func TestPilotModeEnv(t *testing.T) {
	c, err := Load(env(map[string]string{
		"MODE": "dev", "PILOT_MODE": "true", "SERVICE_PAUSED": "true",
		"PILOT_DAILY_USER_CAP_MINOR": "5000000",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !c.PilotMode || !c.ServicePaused || c.PilotDailyUserCapMinor != 5_000_000 {
		t.Fatalf("%+v", c)
	}
}

func TestModeRequired(t *testing.T) {
	if _, err := Load(env(nil)); err == nil || !strings.Contains(err.Error(), "MODE is required") {
		t.Fatalf("got %v", err)
	}
}

func TestProductionFailsFast(t *testing.T) {
	_, err := Load(env(map[string]string{"MODE": "production"}))
	for _, want := range []string{"DATABASE_URL is required", "TOKEN_ENC_KEY and METER_HMAC_KEY", "mock providers"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("missing %q in %v", want, err)
		}
	}
}

func TestBadValues(t *testing.T) {
	_, err := Load(env(map[string]string{
		"MODE": "dev", "TOKEN_ENC_KEY": "abc", "PAYMENT_EXPIRY": "soon", "RESUME_STALE_AFTER": "1s",
		"PAYMENT_PROVIDER": "acme", "RUN_WORKER": "maybe",
	}))
	for _, want := range []string{"TOKEN_ENC_KEY", "PAYMENT_EXPIRY", "RESUME_STALE_AFTER", "PAYMENT_PROVIDER", "RUN_WORKER"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("missing %q in %v", want, err)
		}
	}
}

func TestMemoryStoreNeedsInProcessWorker(t *testing.T) {
	_, err := Load(env(map[string]string{"MODE": "dev", "RUN_WORKER": "false"}))
	if err == nil || !strings.Contains(err.Error(), "in-memory store") {
		t.Fatalf("got %v", err)
	}
	c, err := Load(env(map[string]string{"MODE": "dev", "RUN_WORKER": "false", "DATABASE_URL": "postgres://x",
		"TOKEN_ENC_KEY": hexKey, "METER_HMAC_KEY": hexKey}))
	if err != nil || c.RunWorker || len(c.TokenEncKey) != 32 {
		t.Fatalf("%v %+v", err, c)
	}
}

func TestPaystackKeyMustMatchMode(t *testing.T) {
	base := map[string]string{"MODE": "dev", "PAYMENT_PROVIDER": "paystack"}
	if _, err := Load(env(base)); err == nil || !strings.Contains(err.Error(), "sk_test_") {
		t.Fatalf("missing key: %v", err)
	}
	base["PAYSTACK_SECRET_KEY"] = "sk_live_abc"
	if _, err := Load(env(base)); err == nil || !strings.Contains(err.Error(), "sk_test_") {
		t.Fatalf("live key in dev must be rejected: %v", err)
	}
	base["PAYSTACK_SECRET_KEY"] = "sk_test_abc"
	if c, err := Load(env(base)); err != nil || c.PaymentProvider != "paystack" {
		t.Fatalf("%v", err)
	}
	prod := map[string]string{"MODE": "production", "PAYMENT_PROVIDER": "paystack", "PAYSTACK_SECRET_KEY": "sk_test_abc", "PROVIDER_ENVIRONMENT": "PRODUCTION"}
	if _, err := Load(env(prod)); err == nil || !strings.Contains(err.Error(), "sk_live_") {
		t.Fatalf("test key in production must be rejected: %v", err)
	}
}

func TestVTPassVendingConfig(t *testing.T) {
	if _, err := Load(env(map[string]string{"MODE": "dev", "VENDING_PROVIDER": "vtpass"})); err == nil || !strings.Contains(err.Error(), "VTPASS_API_KEY") {
		t.Fatalf("missing vtpass keys: %v", err)
	}
	c, err := Load(env(map[string]string{
		"MODE": "dev", "VENDING_PROVIDER": "vtpass",
		"VTPASS_API_KEY": "ak", "VTPASS_SECRET_KEY": "sk", "VTPASS_DEFAULT_PHONE": "+2348012345678",
	}))
	if err != nil || c.VendingProvider != "vtpass" || c.VTPassBaseURL != "https://sandbox.vtpass.com/api" {
		t.Fatalf("sandbox default: %v %+v", err, c)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "VENDING_PROVIDER": "acme"})); err == nil || !strings.Contains(err.Error(), "vtpass") {
		t.Fatalf("unknown vending provider: %v", err)
	}
}

func TestAuthConfig(t *testing.T) {
	c, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil || c.AuthMode != "dev" || len(c.OIDCMFAValues) == 0 {
		t.Fatalf("%v %+v", err, c)
	}
	_, err = Load(env(map[string]string{"MODE": "staging", "AUTH_MODE": "dev"}))
	if err == nil || !strings.Contains(err.Error(), "AUTH_MODE=dev is only allowed") {
		t.Fatalf("dev auth outside dev: %v", err)
	}
	_, err = Load(env(map[string]string{"MODE": "staging"}))
	if err == nil || !strings.Contains(err.Error(), "OIDC_ISSUER") {
		t.Fatalf("oidc is the default outside dev and needs config: %v", err)
	}
	_, err = Load(env(map[string]string{"MODE": "staging", "OIDC_ISSUER": "https://i", "OIDC_AUDIENCE": "a", "OIDC_MFA_AMR": "none"}))
	if err == nil || !strings.Contains(err.Error(), "MFA") {
		t.Fatalf("MFA must stay on outside dev: %v", err)
	}
}

func TestNotificationCandidateCutoff(t *testing.T) {
	c, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil || !c.NotificationCandidatesSince.IsZero() {
		t.Fatalf("must default off: %+v %v", c, err)
	}
	for _, bad := range []string{"tomorrow", "2025-01-01T00:00:00", "0001-01-01T00:00:00Z"} {
		if _, err := Load(env(map[string]string{"MODE": "dev", "NOTIFICATION_CANDIDATES_SINCE": bad})); err == nil || !strings.Contains(err.Error(), "NOTIFICATION_CANDIDATES_SINCE") {
			t.Fatalf("bad cutoff %q: %v", bad, err)
		}
	}
	c, err = Load(env(map[string]string{"MODE": "dev", "NOTIFICATION_CANDIDATES_SINCE": "2025-03-01T03:30:00+01:00"}))
	if err != nil || !c.NotificationCandidatesSince.Equal(time.Date(2025, 3, 1, 2, 30, 0, 0, time.UTC)) || c.NotificationCandidatesSince.Location() != time.UTC {
		t.Fatalf("cutoff: %+v %v", c, err)
	}
}

func TestNotificationProvidersAndGiftSMSFlag(t *testing.T) {
	c, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.FeatureGiftSMS || c.SMSProvider != "mock" || c.EmailProvider != "mock" || c.WhatsAppProvider != "mock" || c.NotificationHMACRetention != 365*24*time.Hour {
		t.Fatalf("unexpected dev notification defaults: %+v", c)
	}
	if c.RetentionOTP != 7*24*time.Hour || c.RetentionSession != 90*24*time.Hour || c.RetentionIdempotency != 30*24*time.Hour || c.RetentionFinancial != 7*365*24*time.Hour || c.RetentionBatchSize != 500 || c.RetentionDryRun {
		t.Fatalf("unexpected retention defaults: %+v", c)
	}
	if c.DataExportTTL != 24*time.Hour || c.DataExportInterval != 5*time.Second || c.DataExportBatchSize != 20 {
		t.Fatalf("unexpected data-export defaults: %+v", c)
	}
	if c.AccountErasureCooling != 7*24*time.Hour || c.AccountErasureInterval != 5*time.Second || c.AccountErasureBatchSize != 20 || !c.FeatureAccountErasure {
		t.Fatalf("unexpected account-erasure defaults: %+v", c)
	}
	if !c.FeaturePartnerAPI || !c.FeaturePartnerFloat || c.RatePartnerPerMin != 60 {
		t.Fatalf("unexpected partner-api defaults: %+v", c)
	}
	stg, _ := Load(env(map[string]string{"MODE": "staging"}))
	if stg.FeaturePartnerAPI || stg.FeaturePartnerFloat {
		t.Fatal("FEATURE_PARTNER_API and FEATURE_PARTNER_FLOAT must default off outside dev")
	}
	offPartner, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_PARTNER_API": "false"}))
	if err != nil || offPartner.FeaturePartnerAPI {
		t.Fatalf("expected FEATURE_PARTNER_API=false: %v %+v", err, offPartner)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_PARTNER_API": "yes"})); err == nil || !strings.Contains(err.Error(), "FEATURE_PARTNER_API") {
		t.Fatalf("invalid FEATURE_PARTNER_API must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_PARTNER_FLOAT": "yes"})); err == nil || !strings.Contains(err.Error(), "FEATURE_PARTNER_FLOAT") {
		t.Fatalf("invalid FEATURE_PARTNER_FLOAT must fail: %v", err)
	}

	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_GIFT_SMS": "yes"})); err == nil || !strings.Contains(err.Error(), "FEATURE_GIFT_SMS") {
		t.Fatalf("invalid FEATURE_GIFT_SMS must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "SMS_PROVIDER": "africastalking"})); err == nil || !strings.Contains(err.Error(), "AFRICASTALKING_USERNAME") {
		t.Fatalf("missing AT credentials must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "EMAIL_PROVIDER": "resend"})); err == nil || !strings.Contains(err.Error(), "RESEND_API_KEY") {
		t.Fatalf("missing Resend credentials must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "WHATSAPP_PROVIDER": "whatsapp"})); err == nil || !strings.Contains(err.Error(), "WHATSAPP_PHONE_NUMBER_ID") {
		t.Fatalf("missing WhatsApp credentials must fail: %v", err)
	}
}

func TestObservabilityConfig(t *testing.T) {
	c, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.MetricsAddr != ":9090" || c.MetricsRefreshInterval != time.Minute || c.OTelEndpoint != "" {
		t.Fatalf("unexpected observability defaults: %+v", c)
	}

	offCfg, err := Load(env(map[string]string{"MODE": "dev", "METRICS_ADDR": "off", "OTEL_EXPORTER_OTLP_ENDPOINT": "http://127.0.0.1:4318"}))
	if err != nil || offCfg.MetricsAddr != "" || offCfg.OTelEndpoint != "http://127.0.0.1:4318" {
		t.Fatalf("off metrics / otel endpoint: err=%v cfg=%+v", err, offCfg)
	}

	if _, err := Load(env(map[string]string{"MODE": "dev", "PORT": "8080", "METRICS_ADDR": ":8080"})); err == nil || !strings.Contains(err.Error(), "METRICS_ADDR") {
		t.Fatalf("metrics sharing public HTTP port must fail: %v", err)
	}
}

func TestSplitMeterConfig(t *testing.T) {
	devCfg, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil {
		t.Fatal(err)
	}
	if !devCfg.FeatureSplitMeter || devCfg.PotMaxHold != 72*time.Hour || devCfg.Orchestrator.PotMaxHold != 72*time.Hour {
		t.Fatalf("unexpected dev split-meter defaults: enabled=%v hold=%s", devCfg.FeatureSplitMeter, devCfg.PotMaxHold)
	}

	prodEnv := func(extra map[string]string) map[string]string {
		m := map[string]string{
			"MODE":                 "production",
			"DATABASE_URL":         "postgres://user:pass@localhost:5432/meterly",
			"TOKEN_ENC_KEY":        strings.Repeat("ab", 32),
			"METER_HMAC_KEY":       strings.Repeat("cd", 32),
			"PAYMENT_PROVIDER":     "paystack",
			"PAYSTACK_SECRET_KEY":  "sk_live_12345",
			"PROVIDER_ENVIRONMENT": "PRODUCTION",
			"VENDING_PROVIDER":     "mock",
			"REMOTE_PROVIDER":      "none",
			"OIDC_ISSUER":          "https://auth.meterly.ng",
			"OIDC_AUDIENCE":        "meterly-api",
			"OIDC_JWKS_URL":        "https://auth.meterly.ng/.well-known/jwks.json",
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}

	// Staging with real non-mock check: check FeatureSplitMeter default false outside dev even when config errors on mock vending.
	stgCfg, _ := Load(env(prodEnv(map[string]string{"MODE": "staging", "PAYSTACK_SECRET_KEY": "sk_test_123", "PROVIDER_ENVIRONMENT": "SANDBOX"})))
	if stgCfg.FeatureSplitMeter {
		t.Fatalf("FEATURE_SPLIT_METER must default to false outside dev")
	}

	if _, err := Load(env(map[string]string{"MODE": "dev", "POT_MAX_HOLD": "200h"})); err == nil || !strings.Contains(err.Error(), "POT_MAX_HOLD") {
		t.Fatalf("POT_MAX_HOLD above 168h must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_SPLIT_METER": "maybe"})); err == nil || !strings.Contains(err.Error(), "FEATURE_SPLIT_METER") {
		t.Fatalf("invalid FEATURE_SPLIT_METER must fail: %v", err)
	}
}

func TestAutoPowerConfig(t *testing.T) {
	devCfg, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil {
		t.Fatal(err)
	}
	if devCfg.FeatureAutoPower {
		t.Fatalf("FEATURE_AUTOPOWER must default to false even in dev")
	}
	if devCfg.MeterReadingProvider != "mock" || devCfg.AutoPowerInterval != 30*time.Second ||
		devCfg.Orchestrator.AutoPowerDailyMaxMinor != 10000000 || devCfg.Orchestrator.AutoPowerPollInterval != 4*time.Hour {
		t.Fatalf("unexpected dev autopower defaults: %+v", devCfg)
	}

	onCfg, err := Load(env(map[string]string{
		"MODE":                      "dev",
		"FEATURE_AUTOPOWER":         "true",
		"AUTOPOWER_DAILY_MAX_MINOR": "5000000",
		"AUTOPOWER_INTERVAL":        "10s",
		"AUTOPOWER_POLL_INTERVAL":   "2h",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !onCfg.FeatureAutoPower || onCfg.AutoPowerInterval != 10*time.Second ||
		onCfg.Orchestrator.AutoPowerDailyMaxMinor != 5000000 || onCfg.Orchestrator.AutoPowerPollInterval != 2*time.Hour {
		t.Fatalf("unexpected explicit autopower config: %+v", onCfg)
	}

	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_AUTOPOWER": "maybe"})); err == nil || !strings.Contains(err.Error(), "FEATURE_AUTOPOWER") {
		t.Fatalf("invalid FEATURE_AUTOPOWER must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "AUTOPOWER_DAILY_MAX_MINOR": "0"})); err == nil || !strings.Contains(err.Error(), "AUTOPOWER_DAILY_MAX_MINOR") {
		t.Fatalf("zero AUTOPOWER_DAILY_MAX_MINOR must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "METER_READING_PROVIDER": "unknown"})); err == nil || !strings.Contains(err.Error(), "METER_READING_PROVIDER") {
		t.Fatalf("unsupported METER_READING_PROVIDER must fail: %v", err)
	}
}

func TestPowerDeskConfig(t *testing.T) {
	devCfg, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil {
		t.Fatal(err)
	}
	if devCfg.FeaturePowerDesk {
		t.Fatalf("FEATURE_POWER_DESK must default to false even in dev")
	}

	onCfg, err := Load(env(map[string]string{
		"MODE":               "dev",
		"FEATURE_POWER_DESK": "true",
	}))
	if err != nil || !onCfg.FeaturePowerDesk {
		t.Fatalf("expected FEATURE_POWER_DESK=true to enable PowerDesk: %v %+v", err, onCfg)
	}

	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_POWER_DESK": "invalid"})); err == nil || !strings.Contains(err.Error(), "FEATURE_POWER_DESK") {
		t.Fatalf("invalid FEATURE_POWER_DESK must fail: %v", err)
	}
}

func TestOfflineChannelsConfig(t *testing.T) {
	devCfg, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil {
		t.Fatal(err)
	}
	if devCfg.FeatureUSSD || devCfg.FeatureWhatsApp {
		t.Fatalf("FEATURE_USSD and FEATURE_WHATSAPP must default to false: %+v", devCfg)
	}

	onCfg, err := Load(env(map[string]string{
		"MODE":             "dev",
		"FEATURE_USSD":     "true",
		"FEATURE_WHATSAPP": "true",
		"USSD_ALLOWED_IPS": "127.0.0.1/32,196.201.214.0/24",
	}))
	if err != nil || !onCfg.FeatureUSSD || !onCfg.FeatureWhatsApp || len(onCfg.USSDAllowedIPs) != 2 {
		t.Fatalf("expected offline channels enabled: %v %+v", err, onCfg)
	}

	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_USSD": "bad"})); err == nil || !strings.Contains(err.Error(), "FEATURE_USSD") {
		t.Fatalf("invalid FEATURE_USSD must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_WHATSAPP": "bad"})); err == nil || !strings.Contains(err.Error(), "FEATURE_WHATSAPP") {
		t.Fatalf("invalid FEATURE_WHATSAPP must fail: %v", err)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "USSD_ALLOWED_IPS": "not-an-ip"})); err == nil || !strings.Contains(err.Error(), "USSD_ALLOWED_IPS") {
		t.Fatalf("invalid USSD_ALLOWED_IPS must fail: %v", err)
	}
}

func TestHouseholdsConfig(t *testing.T) {
	dev, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil || !dev.FeatureHouseholds {
		t.Fatalf("FEATURE_HOUSEHOLDS must default true in dev: %v %+v", err, dev)
	}
	off, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_HOUSEHOLDS": "false"}))
	if err != nil || off.FeatureHouseholds {
		t.Fatalf("expected FEATURE_HOUSEHOLDS=false: %v %+v", err, off)
	}
}

func TestSupportConfig(t *testing.T) {
	off, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_SUPPORT": "false"}))
	if err != nil || off.FeatureSupport {
		t.Fatalf("expected FEATURE_SUPPORT=false: %v %+v", err, off)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_SUPPORT": "maybe"})); err == nil || !strings.Contains(err.Error(), "FEATURE_SUPPORT") {
		t.Fatalf("invalid FEATURE_SUPPORT must fail: %v", err)
	}
}

func TestRemoteHTTPConfig(t *testing.T) {
	if _, err := Load(env(map[string]string{"MODE": "dev", "REMOTE_PROVIDER": "http"})); err == nil || !strings.Contains(err.Error(), "REMOTE_HES") {
		t.Fatalf("http remote without URL/secret must fail: %v", err)
	}
	out, in := strings.Repeat("o", 32), strings.Repeat("i", 32)
	c, err := Load(env(map[string]string{
		"MODE":                     "dev",
		"REMOTE_PROVIDER":          "http",
		"REMOTE_HES_BASE_URL":      "http://127.0.0.1:9099",
		"REMOTE_HES_HMAC_OUTBOUND": out,
		"REMOTE_HES_HMAC_INBOUND":  in,
	}))
	if err != nil || c.RemoteProvider != "http" || c.RemoteHESHMACOutbound != out || c.RemoteHESHMACInbound != in {
		t.Fatalf("http remote: err=%v cfg=%+v", err, c)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "REMOTE_PROVIDER": "hexing"})); err == nil || !strings.Contains(err.Error(), "REMOTE_PROVIDER") {
		t.Fatalf("invented vendor remote must fail: %v", err)
	}
}

func TestREQ060_Secret31BytesFailsToStart(t *testing.T) {
	_, err := Load(env(map[string]string{
		"MODE":                     "dev",
		"REMOTE_PROVIDER":          "http",
		"REMOTE_HES_BASE_URL":      "http://127.0.0.1:9099",
		"REMOTE_HES_HMAC_OUTBOUND": strings.Repeat("o", 31),
		"REMOTE_HES_HMAC_INBOUND":  strings.Repeat("i", 32),
	}))
	if err == nil || !strings.Contains(err.Error(), "REMOTE_HES_HMAC_OUTBOUND") {
		t.Fatalf("31-byte outbound secret must fail to start: %v", err)
	}
	_, err = Load(env(map[string]string{
		"MODE":                   "dev",
		"REMOTE_PROVIDER":        "http",
		"REMOTE_HES_BASE_URL":    "http://127.0.0.1:9099",
		"REMOTE_HES_HMAC_SECRET": strings.Repeat("x", 32),
	}))
	if err == nil || !strings.Contains(err.Error(), "retired") {
		t.Fatalf("retired single secret must fail: %v", err)
	}
}

func TestOwnershipNameMatchOffOutsideDev(t *testing.T) {
	if c, err := Load(env(map[string]string{"MODE": "dev"})); err != nil || !c.FeatureOwnershipNameMatch {
		t.Fatalf("dev default: %v %+v", err, c.FeatureOwnershipNameMatch)
	}
	c, _ := Load(env(map[string]string{"MODE": "staging"}))
	if c.FeatureOwnershipNameMatch {
		t.Fatal("self-service ownership name match must default off outside dev")
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_OWNERSHIP_NAME_MATCH": "maybe"})); err == nil {
		t.Fatal("invalid flag value accepted")
	}
}

func TestRiskEngineFlag(t *testing.T) {
	off, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_RISK_ENGINE": "false"}))
	if err != nil || off.FeatureRiskEngine {
		t.Fatalf("expected FEATURE_RISK_ENGINE=false: %v %+v", err, off)
	}
	if _, err := Load(env(map[string]string{"MODE": "dev", "FEATURE_RISK_ENGINE": "maybe"})); err == nil || !strings.Contains(err.Error(), "FEATURE_RISK_ENGINE") {
		t.Fatalf("invalid FEATURE_RISK_ENGINE must fail: %v", err)
	}
}
