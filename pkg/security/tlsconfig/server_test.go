//go:build unit

package tlsconfig_test

import (
	"crypto/tls"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

func TestNewServer(t *testing.T) {
	server, certFile, keyFile := writeServerFiles(t)

	srv, err := tlsconfig.NewServer(certFile, keyFile)

	require.NoError(t, err)
	config := srv.Config()
	require.Equal(t, uint16(tls.VersionTLS13), config.MinVersion)
	cert, err := config.GetCertificate(&tls.ClientHelloInfo{})
	require.NoError(t, err)
	require.Equal(t, &tls.Certificate{
		Certificate: [][]byte{server.Certificate.Raw},
		PrivateKey:  server.Signer,
		Leaf:        server.Certificate,
	}, cert)
}

func TestNewServerFails(t *testing.T) {
	_, _, keyFile := writeServerFiles(t)
	certFile := filepath.Join(t.TempDir(), "missing.crt")

	_, err := tlsconfig.NewServer(certFile, keyFile)

	require.ErrorIs(t, err, os.ErrNotExist)
	require.EqualError(t, err, "loading server key pair: open "+certFile+": no such file or directory")
}

func writeServerFiles(t *testing.T) (server *pki.Leaf, certFile, keyFile string) {
	t.Helper()
	root, err := pki.NewRootCA("Root CA", 2*time.Hour)
	require.NoError(t, err)
	server, err = root.NewServerCert("inventory-api", []string{"inventory-api.vehicle-sharing.local"}, time.Hour)
	require.NoError(t, err)
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	require.NoError(t, err)

	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	require.NoError(t, os.WriteFile(certFile, pki.EncodeCertificatesPEM(server.Certificate), 0o600))
	require.NoError(t, os.WriteFile(keyFile, key, 0o600))
	return server, certFile, keyFile
}
