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

const serveStopTimeout = time.Second

func TestShutdownOnDone(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	server := &http.Server{}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	ctx, cancel := context.WithCancel(context.Background())

	shutdown := make(chan error, 1)
	go func() { shutdown <- httpserver.ShutdownOnDone(ctx, server) }()
	cancel()

	select {
	case err := <-served:
		require.ErrorIs(t, err, http.ErrServerClosed)
	case <-time.After(serveStopTimeout):
		t.Fatal("server still serving after context cancellation")
	}
	require.NoError(t, <-shutdown)
}
