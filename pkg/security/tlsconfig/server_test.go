//go:build unit

package tlsconfig_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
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

// TestNewServer covers the PKCS#8 key pki writes; step-ca writes SEC1 (EC PRIVATE KEY) instead.
func TestNewServerAcceptsASEC1Key(t *testing.T) {
	server, certFile, keyFile := writeServerFiles(t)
	der, err := x509.MarshalECPrivateKey(server.Signer.(*ecdsa.PrivateKey))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), 0o600))

	srv, err := tlsconfig.NewServer(certFile, keyFile)

	require.NoError(t, err)
	cert, err := srv.Config().GetCertificate(&tls.ClientHelloInfo{})
	require.NoError(t, err)
	require.Equal(t, server.Signer, cert.PrivateKey)
}

func TestNewServerFails(t *testing.T) {
	_, _, keyFile := writeServerFiles(t)
	certFile := filepath.Join(t.TempDir(), "missing.crt")

	_, err := tlsconfig.NewServer(certFile, keyFile)

	require.ErrorIs(t, err, os.ErrNotExist)
	require.EqualError(t, err, "loading server key pair: open "+certFile+": no such file or directory")
}

func TestServerReloadRejectsAnExpiredCertificate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		current, certFile, keyFile := writeServerFiles(t)
		srv, err := tlsconfig.NewServer(certFile, keyFile)
		require.NoError(t, err)
		renewServerFiles(t, certFile, keyFile)
		time.Sleep(2 * time.Hour)

		err = srv.Reload()

		var invalid x509.CertificateInvalidError
		require.ErrorAs(t, err, &invalid)
		require.Equal(t, x509.Expired, invalid.Reason)
		require.EqualError(t, err, "checking server certificate: x509: certificate has expired or is not yet valid: "+
			"current time 2000-01-01T02:00:00Z is after 2000-01-01T01:00:00Z")
		requireServes(t, srv, current)
	})
}

func TestServerReloadOn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, certFile, keyFile := writeServerFiles(t)
		srv, err := tlsconfig.NewServer(certFile, keyFile)
		require.NoError(t, err)
		signals := make(chan os.Signal, 1)
		reloaded := make(chan error, 1)
		go srv.ReloadOn(t.Context(), signals, func(err error) { reloaded <- err })
		renewServerFiles(t, certFile, keyFile)
		signals <- syscall.SIGHUP
		require.NoError(t, <-reloaded)

		renewed := renewServerFiles(t, certFile, keyFile)
		signals <- syscall.SIGHUP

		require.NoError(t, <-reloaded)
		requireServes(t, srv, renewed)
	})
}

func TestServerReloadOnReturnsWhenContextIsDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, certFile, keyFile := writeServerFiles(t)
		srv, err := tlsconfig.NewServer(certFile, keyFile)
		require.NoError(t, err)
		ctx, cancel := context.WithCancel(t.Context())
		var returned sync.WaitGroup
		returned.Go(func() { srv.ReloadOn(ctx, make(chan os.Signal), func(error) {}) })

		cancel()

		returned.Wait()
	})
}

// renewServerFiles replaces the served files like a renewer does: new files are written
// aside and renamed over the served ones (atomic).
func renewServerFiles(t *testing.T, certFile, keyFile string) (renewed *pki.Leaf) {
	t.Helper()
	renewed, renewedCertFile, renewedKeyFile := writeServerFiles(t)
	require.NoError(t, os.Rename(renewedCertFile, certFile))
	require.NoError(t, os.Rename(renewedKeyFile, keyFile))
	return renewed
}

func requireServes(t *testing.T, srv *tlsconfig.Server, leaf *pki.Leaf) {
	t.Helper()
	cert, err := srv.Config().GetCertificate(&tls.ClientHelloInfo{})
	require.NoError(t, err)
	require.Equal(t, leaf.Certificate.SerialNumber, cert.Leaf.SerialNumber)
}

// writeServerFiles writes the files like devcerts does: a PEM certificate and the PKCS#8
// key from pki.EncodePrivateKeyPEM.
func writeServerFiles(t *testing.T) (server *pki.Leaf, certFile, keyFile string) {
	t.Helper()
	server = newServerCert(t, newRootCA(t, "Root CA"))
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	require.NoError(t, err)

	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	require.NoError(t, os.WriteFile(certFile, pki.EncodeCertificatesPEM(server.Certificate), 0o600))
	require.NoError(t, os.WriteFile(keyFile, key, 0o600))
	return server, certFile, keyFile
}
