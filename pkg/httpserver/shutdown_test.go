//go:build unit

package httpserver_test

import (
	"context"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/httpserver"
)

const (
	serveStopTimeout = time.Second
	shutdownTimeout  = 10 * time.Millisecond
)

func TestShutdownOnDone(t *testing.T) {
	server, served, _ := serve(t, nil)
	shutdown := shutdownOnCancel(server)

	select {
	case err := <-served:
		require.ErrorIs(t, err, http.ErrServerClosed)
	case <-time.After(serveStopTimeout):
		t.Fatal("server still serving after context cancellation")
	}
	require.NoError(t, <-shutdown)
}

func TestShutdownOnDoneTimesOutWithInFlightRequest(t *testing.T) {
	var started, release sync.WaitGroup
	started.Add(1)
	release.Add(1)
	t.Cleanup(release.Done)
	server, _, url := serve(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		started.Done()
		release.Wait()
	}))
	go func() { _, _ = http.Get(url) }()
	started.Wait()
	shutdown := shutdownOnCancel(server)

	select {
	case err := <-shutdown:
		require.ErrorIs(t, err, context.DeadlineExceeded)
	case <-time.After(serveStopTimeout):
		t.Fatal("shutdown not bounded by timeout")
	}
}

func serve(t *testing.T, handler http.Handler) (*http.Server, <-chan error, string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	server := &http.Server{Handler: handler}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	return server, served, "http://" + listener.Addr().String()
}

func shutdownOnCancel(server *http.Server) <-chan error {
	ctx, cancel := context.WithCancel(context.Background())
	shutdown := make(chan error, 1)
	go func() { shutdown <- httpserver.ShutdownOnDone(ctx, server, shutdownTimeout) }()
	cancel()
	return shutdown
}
