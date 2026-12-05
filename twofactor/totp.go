// Package twofactor implements time-based one-time passwords (RFC 6238) as authenticator apps use them:
// HMAC-SHA1, 6 digits, 30-second steps.
package twofactor

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	digits = 6
	period = 30
	// window accepts the previous and next step too, for phones whose clock drifts a little.
	window = 1
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns a random 160-bit secret in the base32 form authenticator apps accept.
func NewSecret() string {
	return encoding.EncodeToString(randomBytes(20))
}

// Code returns the code for the 30-second step containing t.
func Code(secret string, t time.Time) (string, error) {
	return codeAt(secret, step(t))
}

// Verify reports whether code is valid at t, and returns the step it matched. Callers store the step
// so the same code cannot be used twice.
func Verify(secret, code string, t time.Time) (int64, bool) {
	code = strings.ReplaceAll(code, " ", "")
	if len(code) != digits {
		return 0, false
	}

	current := step(t)
	for s := current - window; s <= current+window; s++ {
		want, err := codeAt(secret, s)
		if err == nil && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return s, true
		}
	}

	return 0, false
}

// URI returns the otpauth:// link that QR codes for authenticator apps encode.
func URI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	query := url.Values{"secret": {secret}, "issuer": {issuer}}

	return "otpauth://totp/" + label + "?" + query.Encode()
}

func step(t time.Time) int64 {
	return t.Unix() / period
}

func codeAt(secret string, counter int64) (string, error) {
	key, err := encoding.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", fmt.Errorf("twofactor: invalid secret: %w", err)
	}

	mac := hmac.New(sha1.New, key)
	_ = binary.Write(mac, binary.BigEndian, counter)
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:]) & 0x7fffffff

	return fmt.Sprintf("%0*d", digits, value%1_000_000), nil
}
