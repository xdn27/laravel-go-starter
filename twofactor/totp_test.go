package twofactor

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

// rfcSecret is the SHA-1 key from RFC 6238's test vectors.
var rfcSecret = base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))

func TestCodeMatchesTheRFCTestVectors(t *testing.T) {
	vectors := map[int64]string{
		59:          "287082",
		1111111109:  "081804",
		1111111111:  "050471",
		1234567890:  "005924",
		2000000000:  "279037",
		20000000000: "353130",
	}

	for unix, want := range vectors {
		got, err := Code(rfcSecret, time.Unix(unix, 0))
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Code at %d = %s, want %s", unix, got, want)
		}
	}
}

func TestVerifyAcceptsOneStepOfClockDrift(t *testing.T) {
	now := time.Unix(1111111111, 0)
	previous, _ := Code(rfcSecret, now.Add(-30*time.Second))
	stale, _ := Code(rfcSecret, now.Add(-90*time.Second))

	if _, ok := Verify(rfcSecret, previous, now); !ok {
		t.Error("the previous step's code was rejected")
	}
	if _, ok := Verify(rfcSecret, stale, now); ok {
		t.Error("a code three steps old was accepted")
	}
	if _, ok := Verify(rfcSecret, "12345", now); ok {
		t.Error("a short code was accepted")
	}
}

func TestNewSecretsAreUniqueAndUsable(t *testing.T) {
	a, b := NewSecret(), NewSecret()
	if a == b || len(a) != 32 {
		t.Fatalf("NewSecret() = %q, %q", a, b)
	}
	if _, err := Code(a, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestRecoveryCodes(t *testing.T) {
	codes := RecoveryCodes(8)
	if len(codes) != 8 || len(codes[0]) != 11 || codes[0][5] != '-' {
		t.Fatalf("RecoveryCodes(8) = %v", codes)
	}
	if NormalizeRecoveryCode(" ABCDE-fghij ") != "abcde-fghij" {
		t.Error("NormalizeRecoveryCode did not normalize")
	}
}

func TestQRCodeSVG(t *testing.T) {
	svg, err := QRCodeSVG(URI("Starter", "budi@example.com", rfcSecret))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, `fill="#000"`) {
		t.Fatalf("unexpected SVG: %.80s", svg)
	}
}

func TestURI(t *testing.T) {
	got := URI("My App", "budi@example.com", "ABC")
	want := "otpauth://totp/My%20App:budi@example.com?issuer=My+App&secret=ABC"
	if got != want {
		t.Errorf("URI = %s, want %s", got, want)
	}
}
