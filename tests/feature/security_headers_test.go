package feature_test

import (
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

var nonceInPolicy = regexp.MustCompile(`'nonce-([^']+)'`)

func TestPagesSendSecurityHeaders(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/login").
		AssertOK().
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeader("Cross-Origin-Opener-Policy", "same-origin").
		AssertHeader("X-Frame-Options", "SAMEORIGIN").
		AssertHeaderContains("Content-Security-Policy", "object-src 'none'").
		AssertHeaderMissing("Strict-Transport-Security")

	match := nonceInPolicy.FindStringSubmatch(res.Header.Get("Content-Security-Policy"))
	if match == nil {
		t.Fatal("the policy has no nonce")
	}

	// A <script> without the nonce would be blocked, so every executable one must carry it.
	scripts := regexp.MustCompile(`<script[^>]*>`).FindAllString(res.Body, -1)
	if len(scripts) == 0 {
		t.Fatal("the page has no scripts")
	}
	for _, tag := range scripts {
		if strings.Contains(tag, `type="application/json"`) {
			continue
		}
		if !strings.Contains(tag, `nonce="`+match[1]+`"`) {
			t.Errorf("script without the nonce: %s", tag)
		}
	}

	other := nonceInPolicy.FindStringSubmatch(client.Get("/login").Header.Get("Content-Security-Policy"))
	if other[1] == match[1] {
		t.Error("two requests got the same nonce")
	}
}

func TestHSTSNeedsHTTPSThroughATrustedProxy(t *testing.T) {
	untrusted := tests.New(t)
	untrusted.WithHeader("X-Forwarded-Proto", "https").Get("/login").AssertHeaderMissing("Strict-Transport-Security")

	trusted := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "*"}))
	trusted.WithHeader("X-Forwarded-Proto", "https").Get("/login").AssertHeader("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
}
