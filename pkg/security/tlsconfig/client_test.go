//go:build unit

package tlsconfig_test

import (
	"crypto/tls"
	"crypto/x509"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

func TestNewClientTrustsOnlyTheGivenRoot(t *testing.T) {
	root := newRootCA(t, "Root CA")
	caFile := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(caFile, pki.EncodeCertificatesPEM(root.Certificate), 0o600))

	config, err := tlsconfig.NewClient(caFile)

	require.NoError(t, err)
	require.Equal(t, uint16(tls.VersionTLS13), config.MinVersion)
	require.NoError(t, verify(t, config, newServerCert(t, root)))
	var unknownAuthority x509.UnknownAuthorityError
	require.ErrorAs(t, verify(t, config, newServerCert(t, newRootCA(t, "Other Root CA"))), &unknownAuthority)
}

func TestNewClientWithoutCAFileUsesTheSystemRoots(t *testing.T) {
	config, err := tlsconfig.NewClient("")

	require.NoError(t, err)
	require.Equal(t, uint16(tls.VersionTLS13), config.MinVersion)
	require.Nil(t, config.RootCAs)
}

func TestNewClientFails(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.crt")
	withoutCertificates := filepath.Join(dir, "empty.crt")
	require.NoError(t, os.WriteFile(withoutCertificates, []byte("not a certificate"), 0o600))

	tests := []struct {
		name    string
		caFile  string
		wantErr string
	}{
		{name: "missing file", caFile: missing, wantErr: "reading CA file: open " + missing + ": no such file or directory"},
		{name: "file without certificates", caFile: withoutCertificates, wantErr: "no certificates found in " + withoutCertificates},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tlsconfig.NewClient(tt.caFile)

			require.EqualError(t, err, tt.wantErr)
		})
	}
}

// verify checks server the way a TLS client using config would during the handshake.
func verify(t *testing.T, config *tls.Config, server *pki.Leaf) error {
	t.Helper()
	_, err := server.Certificate.Verify(x509.VerifyOptions{Roots: config.RootCAs, DNSName: serverDNSName})
	return err
}
