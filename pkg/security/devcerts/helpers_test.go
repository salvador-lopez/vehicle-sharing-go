//go:build unit

package devcerts_test

import (
	"crypto/x509"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	serverCommonName = "inventory-api"
	serverDNSName    = "localhost"
)

func certPool(t *testing.T, file string) *x509.CertPool {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	pool := x509.NewCertPool()
	require.True(t, pool.AppendCertsFromPEM(data))
	return pool
}
