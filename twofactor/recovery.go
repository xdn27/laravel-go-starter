package twofactor

import (
	"crypto/rand"
	"strings"
)

const recoveryAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

// RecoveryCodes returns n single-use codes like "k7p2m-x9qrt", leaving out look-alike characters.
func RecoveryCodes(n int) []string {
	codes := make([]string, n)
	for i := range codes {
		codes[i] = randomString(5) + "-" + randomString(5)
	}

	return codes
}

// NormalizeRecoveryCode forgives the case and spacing people type codes with.
func NormalizeRecoveryCode(code string) string {
	return strings.ToLower(strings.Join(strings.Fields(code), ""))
}

func randomString(n int) string {
	// Bytes past the last whole multiple of the alphabet are skipped, so every character is equally likely.
	limit := byte(256 / len(recoveryAlphabet) * len(recoveryAlphabet))

	s := make([]byte, 0, n)
	for len(s) < n {
		for _, b := range randomBytes(n) {
			if b < limit && len(s) < n {
				s = append(s, recoveryAlphabet[int(b)%len(recoveryAlphabet)])
			}
		}
	}

	return string(s)
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b) // crypto/rand.Read never fails on supported platforms.

	return b
}
