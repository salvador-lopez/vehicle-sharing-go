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

	config, err := tlsconfig.NewServer(certFile, keyFile)

	require.NoError(t, err)
	require.Equal(t, &tls.Config{Certificates: []tls.Certificate{{
		Certificate: [][]byte{server.Certificate.Raw},
		PrivateKey:  server.Signer,
		Leaf:        server.Certificate,
	}}}, config)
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
