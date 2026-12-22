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
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	req := httptest.NewRequest(http.MethodGet, "https://inventory-api.vehicle-sharing.local/", nil)
	req.TLS = &tls.ConnectionState{}
	rec := httptest.NewRecorder()

	middleware.HSTS(next, 2*time.Hour).ServeHTTP(rec, req)

	require.Equal(t, http.StatusTeapot, rec.Code)
	require.Equal(t, "max-age=7200", rec.Header().Get("Strict-Transport-Security"))
}
