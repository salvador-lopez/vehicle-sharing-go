package middleware

import (
	"fmt"
	"net/http"
	"time"
)

const hstsHeader = "Strict-Transport-Security"

// HSTS makes browsers use only HTTPS for this host (every port) during maxAge,
// so a network attacker can't strip TLS by answering a plain HTTP request (RFC 6797).
// It is only sent over TLS: browsers ignore it over plain HTTP, where an attacker could forge it.
// The header is set before calling next because headers added after WriteHeader are lost.
func HSTS(next http.Handler, maxAge time.Duration) http.Handler {
	value := fmt.Sprintf("max-age=%d", maxAge/time.Second)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil {
			w.Header().Set(hstsHeader, value)
		}
		next.ServeHTTP(w, r)
	})
}
