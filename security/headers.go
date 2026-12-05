// Package security hardens every response the application sends.
package security

import (
	"crypto/rand"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// Headers adds the headers Laravel's own SecurityHeaders leaves out. Its Content Security Policy
// runs only scripts that carry the request's nonce: Vite's tags and the views' {{cspNonce}} get it, an
// injected <script> does not.
type Headers struct{}

func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()

	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce))).
		WithHeader("Content-Security-Policy",
			"script-src 'nonce-"+nonce+"' 'strict-dynamic'; object-src 'none'; base-uri 'none'; frame-ancestors 'self'; form-action 'self'").
		WithHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		WithHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()").
		WithHeader("Cross-Origin-Opener-Policy", "same-origin")

	// HSTS only means something over HTTPS; behind a load balancer this needs TRUSTED_PROXIES.
	if r.IsSecure() {
		res = res.WithHeader("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	return res
}
