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
	root, server, certFile, keyFile := writeServerFiles(t)

	config, err := tlsconfig.NewServer(certFile, keyFile)
	require.NoError(t, err)

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.TLS = config
	srv.StartTLS()
	t.Cleanup(srv.Close)
	roots := x509.NewCertPool()
	roots.AddCert(root.Certificate)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: serverDNSName}}}

	resp, err := client.Get(srv.URL)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, server.Certificate, resp.TLS.PeerCertificates[0])
}

func writeServerFiles(t *testing.T) (root *pki.CA, server *pki.Leaf, certFile, keyFile string) {
	t.Helper()
	root, err := pki.NewRootCA("Root CA", 3*time.Hour)
	require.NoError(t, err)
	intermediate, err := root.NewIntermediateCA("Intermediate CA", 2*time.Hour)
	require.NoError(t, err)
	server, err = intermediate.NewServerCert("inventory-api", []string{serverDNSName}, time.Hour)
	require.NoError(t, err)
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	require.NoError(t, err)

	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	require.NoError(t, os.WriteFile(certFile, pki.EncodeCertificatesPEM(server.Certificate, intermediate.Certificate), 0o600))
	require.NoError(t, os.WriteFile(keyFile, key, 0o600))
	return root, server, certFile, keyFile
}
