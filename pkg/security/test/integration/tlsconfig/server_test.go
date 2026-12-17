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
	root, certFile, keyFile := writeServerFiles(t)

	url := startServer(t, certFile, keyFile)

	resp, err := newClient(root).Get(url)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestNewServerRejectedByClientTrustingAnotherRoot(t *testing.T) {
	_, certFile, keyFile := writeServerFiles(t)
	otherRoot, err := pki.NewRootCA("Other Root CA", time.Hour)
	require.NoError(t, err)

	url := startServer(t, certFile, keyFile)

	_, err = newClient(otherRoot).Get(url)

	var unknownAuthority x509.UnknownAuthorityError
	require.ErrorAs(t, err, &unknownAuthority)
	require.Equal(t, "inventory-api", unknownAuthority.Cert.Subject.CommonName)
}

func TestNewServerRejectedWhenChainMissesIntermediate(t *testing.T) {
	root, err := pki.NewRootCA("Root CA", 3*time.Hour)
	require.NoError(t, err)
	intermediate, err := root.NewIntermediateCA("Intermediate CA", 2*time.Hour)
	require.NoError(t, err)
	server, err := intermediate.NewServerCert("inventory-api", []string{serverDNSName}, time.Hour)
	require.NoError(t, err)
	certFile, keyFile := writeKeyPair(t, server)

	url := startServer(t, certFile, keyFile)

	_, err = newClient(root).Get(url)

	var unknownAuthority x509.UnknownAuthorityError
	require.ErrorAs(t, err, &unknownAuthority)
	require.Equal(t, "inventory-api", unknownAuthority.Cert.Subject.CommonName)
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

func newClient(root *pki.CA) *http.Client {
	roots := x509.NewCertPool()
	roots.AddCert(root.Certificate)
	return &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: serverDNSName}}}
}

func writeServerFiles(t *testing.T) (root *pki.CA, certFile, keyFile string) {
	t.Helper()
	root, err := pki.NewRootCA("Root CA", 2*time.Hour)
	require.NoError(t, err)
	server, err := root.NewServerCert("inventory-api", []string{serverDNSName}, time.Hour)
	require.NoError(t, err)
	certFile, keyFile = writeKeyPair(t, server)
	return root, certFile, keyFile
}

func writeKeyPair(t *testing.T, leaf *pki.Leaf, intermediates ...*x509.Certificate) (certFile, keyFile string) {
	t.Helper()
	key, err := pki.EncodePrivateKeyPEM(leaf.Signer)
	require.NoError(t, err)

	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "leaf.crt"), filepath.Join(dir, "leaf.key")
	chain := append([]*x509.Certificate{leaf.Certificate}, intermediates...)
	require.NoError(t, os.WriteFile(certFile, pki.EncodeCertificatesPEM(chain...), 0o600))
	require.NoError(t, os.WriteFile(keyFile, key, 0o600))
	return certFile, keyFile
}
