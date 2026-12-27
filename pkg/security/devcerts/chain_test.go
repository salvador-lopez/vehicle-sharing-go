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

func TestWriteChain(t *testing.T) {
	dir := t.TempDir()

	err := devcerts.WriteChain(dir, serverCommonName, []string{serverDNSName})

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

func TestWriteChainFails(t *testing.T) {
	missingDir := filepath.Join(t.TempDir(), "missing")

	tests := []struct {
		name       string
		outDir     string
		commonName string
		dnsNames   []string
		err        error
		errMsg     string
	}{
		{
			name:       "empty common name",
			outDir:     t.TempDir(),
			commonName: "",
			dnsNames:   []string{serverDNSName},
			err:        pki.ErrEmptyCommonName,
			errMsg:     "issuing server certificate: common name must not be empty",
		},
		{
			name:       "no DNS names",
			outDir:     t.TempDir(),
			commonName: serverCommonName,
			dnsNames:   nil,
			err:        pki.ErrNoDNSNames,
			errMsg:     "issuing server certificate: at least one DNS name is required",
		},
		{
			name:       "output directory is missing",
			outDir:     missingDir,
			commonName: serverCommonName,
			dnsNames:   []string{serverDNSName},
			err:        os.ErrNotExist,
			errMsg:     "writing ca.crt: open " + filepath.Join(missingDir, devcerts.CAFile) + ": no such file or directory",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := devcerts.WriteChain(tt.outDir, tt.commonName, tt.dnsNames)

			require.ErrorIs(t, err, tt.err)
			require.EqualError(t, err, tt.errMsg)
		})
	}
}
