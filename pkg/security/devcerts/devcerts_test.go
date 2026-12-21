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

const (
	serverCommonName = "inventory-api"
	serverDNSName    = "localhost"
)

func TestWrite(t *testing.T) {
	dir := t.TempDir()

	err := devcerts.Write(dir, serverCommonName, []string{serverDNSName})

	require.NoError(t, err)
	serverCert, err := tls.LoadX509KeyPair(filepath.Join(dir, devcerts.ServerCertFile), filepath.Join(dir, devcerts.ServerKeyFile))
	require.NoError(t, err)
	require.Equal(t, serverCommonName, serverCert.Leaf.Subject.CommonName)
	_, err = serverCert.Leaf.Verify(x509.VerifyOptions{
		DNSName:       serverDNSName,
		Roots:         certPool(t, filepath.Join(dir, devcerts.CAFile)),
		Intermediates: certPool(t, filepath.Join(dir, devcerts.ServerCertFile)),
	})
	require.NoError(t, err)
	info, err := os.Stat(filepath.Join(dir, devcerts.ServerKeyFile))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestWriteFails(t *testing.T) {
	missingDir := filepath.Join(t.TempDir(), "missing")

	tests := []struct {
		name     string
		outDir   string
		dnsNames []string
		err      error
		errMsg   string
	}{
		{
			name:     "no DNS names",
			outDir:   t.TempDir(),
			dnsNames: nil,
			err:      pki.ErrNoDNSNames,
			errMsg:   "issuing server certificate: at least one DNS name is required",
		},
		{
			name:     "output directory is missing",
			outDir:   missingDir,
			dnsNames: []string{serverDNSName},
			err:      os.ErrNotExist,
			errMsg:   "writing ca.crt: open " + filepath.Join(missingDir, devcerts.CAFile) + ": no such file or directory",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := devcerts.Write(tt.outDir, serverCommonName, tt.dnsNames)

			require.ErrorIs(t, err, tt.err)
			require.EqualError(t, err, tt.errMsg)
		})
	}
}

func certPool(t *testing.T, file string) *x509.CertPool {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	pool := x509.NewCertPool()
	require.True(t, pool.AppendCertsFromPEM(data))
	return pool
}
