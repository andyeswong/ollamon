// Package middleware holds HTTP middleware shared by the ollamon binaries.
package middleware

import "net/http"

// RequireSecret returns middleware that rejects requests lacking the correct
// shared secret, supplied via the X-Secret header or ?secret= query param. When
// secret is empty, auth is disabled and the handler is passed through unchanged
// (telemetry on a trusted/Tailscale-only network needs no token).
func RequireSecret(secret string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		if secret == "" {
			return next
		}
		return func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get("X-Secret")
			if got == "" {
				got = r.URL.Query().Get("secret")
			}
			if got != secret {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next(w, r)
		}
	}
}
