//go:build integration

package tlsconfig

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

// githubChainValidAt is within the validity of the chain github.com served when
// testdata/github.com.pem was captured, so the test doesn't depend on today's date.
var githubChainValidAt = time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

func TestNewClientTrust(t *testing.T) {
	root := newRootCA(t, "Root CA")
	caFile := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(caFile, pki.EncodeCertificatesPEM(root.Certificate), 0o600))
	privateChain := []*x509.Certificate{newServerCert(t, root).Certificate}
	publicChain := readGithubChain(t)

	tests := []struct {
		name          string
		caFile        string
		chain         []*x509.Certificate
		dnsName       string
		currentTime   time.Time
		wantUnknownCA bool
	}{
		{name: "system roots trust a public chain", caFile: "", chain: publicChain, dnsName: "github.com", currentTime: githubChainValidAt},
		{name: "system roots don't trust a private chain", caFile: "", chain: privateChain, dnsName: serverDNSName, wantUnknownCA: true},
		{name: "private root trusts a private chain", caFile: caFile, chain: privateChain, dnsName: serverDNSName},
		{name: "private root doesn't trust a public chain", caFile: caFile, chain: publicChain, dnsName: "github.com", currentTime: githubChainValidAt, wantUnknownCA: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := tlsconfig.NewClient(tt.caFile)
			require.NoError(t, err)

			err = verifyChain(config, tt.chain, tt.dnsName, tt.currentTime)

			if tt.wantUnknownCA {
				requireUnknownAuthority(t, config, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// verifyChain checks chain (leaf first, then the certificates the server sends with it)
// the way a TLS client using config would during the handshake.
func verifyChain(config *tls.Config, chain []*x509.Certificate, dnsName string, currentTime time.Time) error {
	intermediates := x509.NewCertPool()
	for _, cert := range chain[1:] {
		intermediates.AddCert(cert)
	}
	_, err := chain[0].Verify(x509.VerifyOptions{
		Roots:         config.RootCAs,
		Intermediates: intermediates,
		DNSName:       dnsName,
		CurrentTime:   currentTime,
	})
	return err
}

// requireUnknownAuthority accepts the platform's error when config uses the system roots:
// on macOS and Windows Go delegates that verification to the OS, which doesn't return an
// x509.UnknownAuthorityError.
func requireUnknownAuthority(t *testing.T, config *tls.Config, err error) {
	t.Helper()
	if config.RootCAs == nil && runtime.GOOS != "linux" {
		require.Error(t, err)
		return
	}
	var unknownAuthority x509.UnknownAuthorityError
	require.ErrorAs(t, err, &unknownAuthority)
}

func readGithubChain(t *testing.T) []*x509.Certificate {
	t.Helper()
	data, err := os.ReadFile("testdata/github.com.pem")
	require.NoError(t, err)
	var chain []*x509.Certificate
	for block, rest := pem.Decode(data); block != nil; block, rest = pem.Decode(rest) {
		cert, err := x509.ParseCertificate(block.Bytes)
		require.NoError(t, err)
		chain = append(chain, cert)
	}
	return chain
}
