//go:build unit

package httpserver_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/httpserver"
)

const (
	serveStopTimeout = time.Second
	shutdownTimeout  = 10 * time.Millisecond
)

func listen(t *testing.T) (net.Listener, string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	return listener, "http://" + listener.Addr().String()
}

func serve(t *testing.T, handler http.Handler) (*http.Server, <-chan error, string) {
	t.Helper()
	listener, url := listen(t)
	server := &http.Server{Handler: handler}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	return server, served, url
}

func shutdownOnCancel(server *http.Server) <-chan error {
	ctx, cancel := context.WithCancel(context.Background())
	shutdown := make(chan error, 1)
	go func() { shutdown <- httpserver.ShutdownOnDone(ctx, server, shutdownTimeout) }()
	cancel()
	return shutdown
}

// receive returns the next error from errs, failing the test with failure if none arrives in time.
func receive(t *testing.T, errs <-chan error, failure string) error {
	t.Helper()
	select {
	case err := <-errs:
		return err
	case <-time.After(serveStopTimeout):
		t.Fatal(failure)
		return nil
	}
}
