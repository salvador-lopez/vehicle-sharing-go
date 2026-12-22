//go:build unit

package middleware_test

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/http/middleware"
)

func TestHSTS(t *testing.T) {
	tests := []struct {
		name   string
		tls    *tls.ConnectionState
		header []string
	}{
		{name: "sent over TLS", tls: &tls.ConnectionState{}, header: []string{"max-age=7200"}},
		{name: "not sent over plain HTTP", tls: nil, header: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusTeapot)
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.TLS = tt.tls
			rec := httptest.NewRecorder()

			middleware.HSTS(next, 2*time.Hour).ServeHTTP(rec, req)

			require.Equal(t, http.StatusTeapot, rec.Code)
			require.Equal(t, tt.header, rec.Header().Values("Strict-Transport-Security"))
		})
	}
}
