//go:build unit

package devcerts_test

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/devcerts"
	"vehicle-sharing-go/pkg/security/pki"
)

func TestWrite(t *testing.T) {
	dir := t.TempDir()

	err := devcerts.Write(dir, "inventory-api", []string{"localhost"})

	require.NoError(t, err)
	serverCert, err := tls.LoadX509KeyPair(filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key"))
	require.NoError(t, err)
	_, err = serverCert.Leaf.Verify(x509.VerifyOptions{
		DNSName:       "localhost",
		Roots:         certPool(t, filepath.Join(dir, "ca.crt")),
		Intermediates: certPool(t, filepath.Join(dir, "server.crt")),
	})
	require.NoError(t, err)
	info, err := os.Stat(filepath.Join(dir, "server.key"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestWriteFails(t *testing.T) {
	err := devcerts.Write(t.TempDir(), "inventory-api", nil)

	require.ErrorIs(t, err, pki.ErrNoDNSNames)
	require.EqualError(t, err, "issuing server certificate: at least one DNS name is required")
}

func certPool(t *testing.T, file string) *x509.CertPool {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	pool := x509.NewCertPool()
	require.True(t, pool.AppendCertsFromPEM(data))
	return pool
}
