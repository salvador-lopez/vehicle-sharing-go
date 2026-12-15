//go:build unit

package tlsconfig_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/security/pki"
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

func TestNewServer(t *testing.T) {
	intermediate, server, certFile, keyFile := writeServerFiles(t)

	config, err := tlsconfig.NewServer(certFile, keyFile)

	require.NoError(t, err)
	require.Len(t, config.Certificates, 1)
	cert := config.Certificates[0]
	require.Equal(t, [][]byte{server.Certificate.Raw, intermediate.Certificate.Raw}, cert.Certificate)
	require.Equal(t, server.Certificate, cert.Leaf)
	require.Equal(t, server.Signer, cert.PrivateKey)
}

func writeServerFiles(t *testing.T) (intermediate *pki.CA, server *pki.Leaf, certFile, keyFile string) {
	t.Helper()
	root, err := pki.NewRootCA("Root CA", 3*time.Hour)
	require.NoError(t, err)
	intermediate, err = root.NewIntermediateCA("Intermediate CA", 2*time.Hour)
	require.NoError(t, err)
	server, err = intermediate.NewServerCert("inventory-api", []string{"inventory-api.vehicle-sharing.local"}, time.Hour)
	require.NoError(t, err)
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	require.NoError(t, err)

	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	require.NoError(t, os.WriteFile(certFile, pki.EncodeCertificatesPEM(server.Certificate, intermediate.Certificate), 0o600))
	require.NoError(t, os.WriteFile(keyFile, key, 0o600))
	return intermediate, server, certFile, keyFile
}
