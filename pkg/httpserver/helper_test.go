//go:build unit

package httpserver_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/httpserver"
	"vehicle-sharing-go/pkg/security/pki"
)

const (
	runStopTimeout  = time.Second
	shutdownTimeout = 10 * time.Millisecond
	serverName      = "localhost"
)

var noContent = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
})

// listen returns a listener on a free local port and its host:port address.
func listen(t *testing.T) (net.Listener, string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	return listener, listener.Addr().String()
}

// run starts httpserver.Run with server on listener and returns a function that cancels
// its context and the channel that receives its result.
func run(listener net.Listener, server *http.Server) (context.CancelFunc, <-chan error) {
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { result <- httpserver.Run(ctx, server, listener, shutdownTimeout) }()
	return cancel, result
}

// receive returns the next error from errs, failing the test with failure if none arrives in time.
func receive(t *testing.T, errs <-chan error, failure string) error {
	t.Helper()
	select {
	case err := <-errs:
		return err
	case <-time.After(runStopTimeout):
		t.Fatal(failure)
		return nil
	}
}

// tlsConfigs returns a server TLS config with a serverName certificate issued by a new root CA
// and a client TLS config that trusts only that root.
func tlsConfigs(t *testing.T) (server, client *tls.Config) {
	t.Helper()
	root, err := pki.NewRootCA("Root CA", 2*time.Hour)
	require.NoError(t, err)
	leaf, err := root.NewServerCert(serverName, []string{serverName}, time.Hour)
	require.NoError(t, err)
	roots := x509.NewCertPool()
	roots.AddCert(root.Certificate)
	server = &tls.Config{Certificates: []tls.Certificate{{
		Certificate: [][]byte{leaf.Certificate.Raw},
		PrivateKey:  leaf.Signer,
	}}}
	return server, &tls.Config{RootCAs: roots, ServerName: serverName}
}

// newClient returns an HTTP client that gives up after runStopTimeout and uses tlsConfig for HTTPS.
func newClient(tlsConfig *tls.Config) *http.Client {
	return &http.Client{
		Timeout:   runStopTimeout,
		Transport: &http.Transport{TLSClientConfig: tlsConfig},
	}
}

func requireNoContent(t *testing.T, client *http.Client, url string) {
	t.Helper()
	resp, err := client.Get(url)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
}
