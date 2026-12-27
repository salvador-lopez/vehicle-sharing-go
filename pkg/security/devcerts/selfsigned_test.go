//go:build unit

package devcerts_test

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/devcerts"
	"vehicle-sharing-go/pkg/security/pki"
)

func TestWriteSelfSigned(t *testing.T) {
	dir := t.TempDir()

	err := devcerts.WriteSelfSigned(dir, serverCommonName, []string{serverDNSName})

	require.NoError(t, err)
	serverCert, err := tls.LoadX509KeyPair(filepath.Join(dir, devcerts.ServerCertFile), filepath.Join(dir, devcerts.ServerKeyFile))
	require.NoError(t, err)
	require.Len(t, serverCert.Certificate, 1, "a self-signed server sends no intermediates")
	require.Equal(t, serverCommonName, serverCert.Leaf.Subject.CommonName)
	require.Equal(t, serverCommonName, serverCert.Leaf.Issuer.CommonName, "a self-signed certificate is its own issuer")

	caPEM, err := os.ReadFile(filepath.Join(dir, devcerts.CAFile))
	require.NoError(t, err)
	serverPEM, err := os.ReadFile(filepath.Join(dir, devcerts.ServerCertFile))
	require.NoError(t, err)
	require.Equal(t, serverPEM, caPEM, "clients pin the server certificate itself")

	_, err = serverCert.Leaf.Verify(x509.VerifyOptions{
		DNSName: serverDNSName,
		Roots:   certPool(t, filepath.Join(dir, devcerts.CAFile)),
	})
	require.NoError(t, err)
	info, err := os.Stat(filepath.Join(dir, devcerts.ServerKeyFile))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestWriteSelfSignedFails(t *testing.T) {
	missingDir := filepath.Join(t.TempDir(), "missing")
	serverCertBlocked := dirBlocking(t, devcerts.ServerCertFile)
	serverKeyBlocked := dirBlocking(t, devcerts.ServerKeyFile)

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
			errMsg:     "issuing self-signed server certificate: common name must not be empty",
		},
		{
			// x509/asn1 rejects it with an unexported error, so only its message can be asserted.
			name:       "certificate creation rejects a non UTF-8 common name",
			outDir:     t.TempDir(),
			commonName: "\xff\xfe",
			dnsNames:   []string{serverDNSName},
			errMsg:     "issuing self-signed server certificate: creating server certificate: asn1: string not valid UTF-8",
		},
		{
			name:       "no DNS names",
			outDir:     t.TempDir(),
			commonName: serverCommonName,
			dnsNames:   nil,
			err:        pki.ErrNoDNSNames,
			errMsg:     "issuing self-signed server certificate: at least one DNS name is required",
		},
		{
			name:       "output directory is missing",
			outDir:     missingDir,
			commonName: serverCommonName,
			dnsNames:   []string{serverDNSName},
			err:        os.ErrNotExist,
			errMsg:     "writing ca.crt: open " + filepath.Join(missingDir, devcerts.CAFile) + ": no such file or directory",
		},
		{
			name:       "server certificate cannot be written",
			outDir:     serverCertBlocked,
			commonName: serverCommonName,
			dnsNames:   []string{serverDNSName},
			err:        syscall.EISDIR,
			errMsg:     "writing server.crt: open " + filepath.Join(serverCertBlocked, devcerts.ServerCertFile) + ": is a directory",
		},
		{
			name:       "server key cannot be written",
			outDir:     serverKeyBlocked,
			commonName: serverCommonName,
			dnsNames:   []string{serverDNSName},
			err:        syscall.EISDIR,
			errMsg:     "writing server.key: open " + filepath.Join(serverKeyBlocked, devcerts.ServerKeyFile) + ": is a directory",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := devcerts.WriteSelfSigned(tt.outDir, tt.commonName, tt.dnsNames)

			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
			}
			require.EqualError(t, err, tt.errMsg)
		})
	}
}
