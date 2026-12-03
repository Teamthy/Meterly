package heshttp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

const (
	Name            = "heshttp"
	SignatureHeader = "X-Meterly-Signature"
	TimestampHeader = "X-Meterly-Timestamp"
	// WebhookPath is the only inbound confirmation URL (REQ-067).
	WebhookPath = "/v1/webhooks/remote-credit"
	// ReplayWindow is the maximum |now − timestamp| accepted on either
	// side, and the TTL of seen signatures (REQ-059).
	ReplayWindow     = 300 * time.Second
	MinHMACSecretLen = 32
)

// CanonicalString is the v1.1 signing input:
//
//	METHOD\npath\nquery\ntimestamp\nsha256hex(body)
//
// METHOD is uppercase. path is the request URL path (leading slash, no
// query). query is the raw query string without '?'; empty if none.
// timestamp is decimal Unix seconds matching X-Meterly-Timestamp.
// sha256hex(body) is lowercase hex SHA-256 of the exact body bytes
// (the empty body hashes the empty byte string).
func CanonicalString(method, path, query, timestamp string, body []byte) string {
	sum := sha256.Sum256(body)
	var b strings.Builder
	b.Grow(len(method) + len(path) + len(query) + len(timestamp) + 64 + 8)
	b.WriteString(strings.ToUpper(method))
	b.WriteByte('\n')
	b.WriteString(path)
	b.WriteByte('\n')
	b.WriteString(query)
	b.WriteByte('\n')
	b.WriteString(timestamp)
	b.WriteByte('\n')
	b.WriteString(hex.EncodeToString(sum[:]))
	return b.String()
}

// Sign returns the lowercase hex HMAC-SHA256 of CanonicalString.
func Sign(secret, method, path, query, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(CanonicalString(method, path, query, timestamp, body)))
	return hex.EncodeToString(mac.Sum(nil))
}

// SignAt stamps timestamp as Unix seconds of at and returns both headers.
func SignAt(secret, method, path, query string, body []byte, at time.Time) (timestamp, signature string) {
	timestamp = strconv.FormatInt(at.UTC().Unix(), 10)
	return timestamp, Sign(secret, method, path, query, timestamp, body)
}

// Verify checks timestamp window and HMAC. It does not record replays.
func Verify(secret, method, path, query, timestamp, signature string, body []byte, now time.Time, window time.Duration) bool {
	if secret == "" || timestamp == "" || signature == "" {
		return false
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	if window <= 0 {
		window = ReplayWindow
	}
	diff := now.UTC().Unix() - ts
	if diff < 0 {
		diff = -diff
	}
	if diff > int64(window.Seconds()) {
		return false
	}
	got, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil || len(got) != sha256.Size {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(CanonicalString(method, path, query, timestamp, body)))
	return hmac.Equal(got, mac.Sum(nil))
}
