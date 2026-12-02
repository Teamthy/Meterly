package config

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func productionBase() map[string]string {
	return map[string]string{
		"MODE":                   "production",
		"DATABASE_URL":           "postgres://meterly:meterly@localhost:5432/meterly?sslmode=disable",
		"TOKEN_ENC_KEY":          hexKey,
		"METER_HMAC_KEY":         hexKey,
		"PAYMENT_PROVIDER":       "paystack",
		"PAYSTACK_SECRET_KEY":    "sk_live_from_env_only",
		"PROVIDER_ENVIRONMENT":   "PRODUCTION",
		"VENDING_PROVIDER":       "vtpass",
		"VTPASS_API_KEY":         "ak",
		"VTPASS_SECRET_KEY":      "sk",
		"VTPASS_DEFAULT_PHONE":   "+2348012345678",
		"REMOTE_PROVIDER":        "none",
		"METER_READING_PROVIDER": "none",
		"SMS_PROVIDER":           "none",
		"EMAIL_PROVIDER":         "none",
		"WHATSAPP_PROVIDER":      "none",
		"OIDC_ISSUER":            "https://issuer.example",
		"OIDC_AUDIENCE":          "meterly",
	}
}

func TestREQ004_KeysOnlyFromEnv(t *testing.T) {
	root := moduleRoot(t)
	longKey := regexp.MustCompile(`(?:sk_live_|sk_test_|pk_live_|pk_test_)[A-Za-z0-9]{20,}`)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			switch name {
			case ".git", "node_modules", ".next", "dist", "vendor", ".arena-tmp", "docs":
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(name, "_test.go") || strings.Contains(path, string(filepath.Separator)+"testdata"+string(filepath.Separator)) {
			return nil
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".go", ".ts", ".tsx", ".js", ".json", ".yml", ".yaml", ".env", ".sql", ".toml":
		default:
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if longKey.Match(b) {
			t.Errorf("provider key material in %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	c, err := Load(env(productionBase()))
	if err != nil {
		t.Fatalf("production starts with keys from env: %v", err)
	}
	if c.PaystackSecretKey != "sk_live_from_env_only" || c.VTPassAPIKey == "" {
		t.Fatalf("keys must come from env: %+v", c)
	}
}

func TestREQ005_VTPassWalletFloorDefault(t *testing.T) {
	c, err := Load(env(map[string]string{"MODE": "dev"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.VTPassWalletMinMinor != 50_000_000 {
		t.Fatalf("default VTpass floor want 50000000 kobo, got %d", c.VTPassWalletMinMinor)
	}
	c, err = Load(env(map[string]string{"MODE": "dev", "VTPASS_WALLET_MIN_MINOR": "123"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.VTPassWalletMinMinor != 123 {
		t.Fatalf("override: %d", c.VTPassWalletMinMinor)
	}
}

func TestREQProductionExcludedFeaturesOff(t *testing.T) {
	c, err := Load(env(productionBase()))
	if err != nil {
		t.Fatal(err)
	}
	if c.FeaturePayForMe || c.FeatureSplitMeter || c.FeatureAutoPower || c.FeaturePowerDesk ||
		c.FeatureUSSD || c.FeatureWhatsApp || c.FeatureGiftSMS || c.FeaturePartnerAPI ||
		c.FeaturePartnerFloat || c.FeatureFirstPurchaseOffer {
		t.Fatalf("excluded features must default off in production: %+v", c)
	}

	on := productionBase()
	on["FEATURE_PAY_FOR_ME"] = "true"
	on["FEATURE_SPLIT_METER"] = "true"
	on["FEATURE_AUTOPOWER"] = "true"
	on["FEATURE_POWER_DESK"] = "true"
	on["FEATURE_USSD"] = "true"
	on["USSD_SHARED_SECRET"] = "ussd-secret"
	on["USSD_ALLOWED_IPS"] = "10.0.0.1/32"
	on["FEATURE_WHATSAPP"] = "true"
	on["WHATSAPP_APP_SECRET"] = "secret"
	on["WHATSAPP_VERIFY_TOKEN"] = "token"
	on["FEATURE_GIFT_SMS"] = "true"
	on["FEATURE_PARTNER_API"] = "true"
	on["FEATURE_PARTNER_FLOAT"] = "true"
	on["FEATURE_FIRST_PURCHASE_OFFER"] = "true"
	enabled, err := Load(env(on))
	if err != nil {
		t.Fatalf("explicit enable: %v", err)
	}
	if !enabled.FeaturePayForMe || !enabled.FeatureFirstPurchaseOffer || !enabled.FeaturePartnerAPI {
		t.Fatalf("explicit true must enable: %+v", enabled)
	}

	bad := productionBase()
	bad["FEATURE_FIRST_PURCHASE_OFFER"] = "yes"
	if _, err := Load(env(bad)); err == nil || !strings.Contains(err.Error(), "FEATURE_FIRST_PURCHASE_OFFER") {
		t.Fatalf("invalid flag: %v", err)
	}
}

func TestREQ057_RestoreDrillScriptExists(t *testing.T) {
	root := moduleRoot(t)
	b, err := os.ReadFile(filepath.Join(root, "scripts", "restore-drill.sh"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "cmd/integrity") || !strings.Contains(s, "pg_restore") {
		t.Fatalf("restore drill must rebuild from backup and run integrity checker:\n%s", s)
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
