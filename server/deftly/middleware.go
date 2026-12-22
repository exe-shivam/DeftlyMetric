// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"net/http"
	"regexp"
	"strings"
)

var requestIDRE = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// ResolveRequestID validates an incoming X-Request-ID or generates a safe new identifier.
func ResolveRequestID(incoming string) string {
	if requestIDRE.MatchString(incoming) {
		return incoming
	}
	return "req_" + randomHex(8)
}

// SecurityHeadersMiddleware wraps an http.Handler with defensive headers and X-Request-ID.
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := ResolveRequestID(r.Header.Get("X-Request-ID"))
		h := w.Header()
		h.Set("X-Request-ID", reqID)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}
