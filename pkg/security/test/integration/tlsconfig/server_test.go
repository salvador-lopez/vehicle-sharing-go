//go:build integration

package tlsconfig

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

const serverDNSName = "inventory-api.vehicle-sharing.local"

func TestNewServer(t *testing.T) {
	tests := []struct {
		name             string
		writeServerFiles func(t *testing.T, root *pki.CA) (certFile, keyFile string)
	}{
		{
			name: "server issued by the root",
			writeServerFiles: func(t *testing.T, root *pki.CA) (string, string) {
				return writeServerFiles(t, newServerCert(t, root))
			},
		},
		{
			name: "server issued by an intermediate sent in the chain",
			writeServerFiles: func(t *testing.T, root *pki.CA) (string, string) {
				intermediate := newIntermediateCA(t, root)
				return writeServerFiles(t, newServerCert(t, intermediate), intermediate.Certificate)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRootCA(t, "Root CA")
			certFile, keyFile := tt.writeServerFiles(t, root)

			url := startServer(t, certFile, keyFile)

			resp, err := newClient(clientConfig(root)).Get(url)
			require.NoError(t, err)
			t.Cleanup(func() { _ = resp.Body.Close() })
			require.Equal(t, http.StatusOK, resp.StatusCode)
		})
	}
}

func TestNewServerRejectedByClientTrustingAnotherRoot(t *testing.T) {
	server := newServerCert(t, newRootCA(t, "Root CA"))
	certFile, keyFile := writeServerFiles(t, server)
	otherRoot := newRootCA(t, "Other Root CA")

	url := startServer(t, certFile, keyFile)

	_, err := newClient(clientConfig(otherRoot)).Get(url)

	var unknownAuthority x509.UnknownAuthorityError
	require.ErrorAs(t, err, &unknownAuthority)
	require.Equal(t, "inventory-api", unknownAuthority.Cert.Subject.CommonName)
}

func TestNewServerRejectedWhenChainMissesIntermediate(t *testing.T) {
	root := newRootCA(t, "Root CA")
	server := newServerCert(t, newIntermediateCA(t, root))
	certFile, keyFile := writeServerFiles(t, server)

	url := startServer(t, certFile, keyFile)

	_, err := newClient(clientConfig(root)).Get(url)

	var unknownAuthority x509.UnknownAuthorityError
	require.ErrorAs(t, err, &unknownAuthority)
	require.Equal(t, "inventory-api", unknownAuthority.Cert.Subject.CommonName)
}

func TestNewServerRejectedWhenCertificateExpired(t *testing.T) {
	root := newRootCA(t, "Root CA")
	certFile, keyFile := writeServerFiles(t, newServerCert(t, root))

	url := startServer(t, certFile, keyFile)

	config := clientConfig(root)
	config.Time = func() time.Time { return time.Now().Add(2 * time.Hour) }
	_, err := newClient(config).Get(url)

	var invalid x509.CertificateInvalidError
	require.ErrorAs(t, err, &invalid)
	require.Equal(t, x509.Expired, invalid.Reason)
	require.Equal(t, "inventory-api", invalid.Cert.Subject.CommonName)
}

func TestNewServerRejectedWhenHostnameDoesNotMatch(t *testing.T) {
	root := newRootCA(t, "Root CA")
	certFile, keyFile := writeServerFiles(t, newServerCert(t, root))

	url := startServer(t, certFile, keyFile)

	config := clientConfig(root)
	config.ServerName = "fleet-api.vehicle-sharing.local"
	_, err := newClient(config).Get(url)

	var hostname x509.HostnameError
	require.ErrorAs(t, err, &hostname)
	require.Equal(t, "fleet-api.vehicle-sharing.local", hostname.Host)
	require.Equal(t, "inventory-api", hostname.Certificate.Subject.CommonName)
}

func startServer(t *testing.T, certFile, keyFile string) (url string) {
	t.Helper()
	config, err := tlsconfig.NewServer(certFile, keyFile)
	require.NoError(t, err)

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.TLS = config
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv.URL
}

func clientConfig(root *pki.CA) *tls.Config {
	roots := x509.NewCertPool()
	roots.AddCert(root.Certificate)
	return &tls.Config{RootCAs: roots, ServerName: serverDNSName}
}

func newClient(config *tls.Config) *http.Client {
	return &http.Client{Transport: &http.Transport{TLSClientConfig: config}}
}

func newRootCA(t *testing.T, commonName string) *pki.CA {
	t.Helper()
	root, err := pki.NewRootCA(commonName, 3*time.Hour)
	require.NoError(t, err)
	return root
}

func newIntermediateCA(t *testing.T, root *pki.CA) *pki.CA {
	t.Helper()
	intermediate, err := root.NewIntermediateCA("Intermediate CA", 2*time.Hour)
	require.NoError(t, err)
	return intermediate
}

func newServerCert(t *testing.T, issuer *pki.CA) *pki.Leaf {
	t.Helper()
	server, err := issuer.NewServerCert("inventory-api", []string{serverDNSName}, time.Hour)
	require.NoError(t, err)
	return server
}

func writeServerFiles(t *testing.T, server *pki.Leaf, intermediates ...*x509.Certificate) (certFile, keyFile string) {
	t.Helper()
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	require.NoError(t, err)

	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	chain := append([]*x509.Certificate{server.Certificate}, intermediates...)
	require.NoError(t, os.WriteFile(certFile, pki.EncodeCertificatesPEM(chain...), 0o600))
	require.NoError(t, os.WriteFile(keyFile, key, 0o600))
	return certFile, keyFile
}
