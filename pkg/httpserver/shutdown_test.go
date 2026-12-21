//go:build unit

package httpserver_test

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShutdownOnDone(t *testing.T) {
	server, served, _ := serve(t, nil)
	shutdown := shutdownOnCancel(server)

	require.ErrorIs(t, receive(t, served, "server still serving after context cancellation"), http.ErrServerClosed)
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

	require.ErrorIs(t, receive(t, shutdown, "shutdown not bounded by timeout"), context.DeadlineExceeded)
}
