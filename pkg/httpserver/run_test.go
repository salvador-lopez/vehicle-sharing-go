//go:build unit

package httpserver_test

import (
	"context"
	"net"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

const runStillRunning = "run still running after context cancellation"

func TestRun(t *testing.T) {
	client := &http.Client{Timeout: runStopTimeout}
	listener, url := listen(t)
	cancel, result := run(listener, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	resp, err := client.Get(url)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	cancel()
	require.NoError(t, receive(t, result, runStillRunning))
	_, err = client.Get(url)
	require.Error(t, err)
}

func TestRunShutdownTimesOutWithInFlightRequest(t *testing.T) {
	var started, release sync.WaitGroup
	started.Add(1)
	release.Add(1)
	t.Cleanup(release.Done)
	listener, url := listen(t)
	cancel, result := run(listener, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		started.Done()
		release.Wait()
	}))
	go func() { _, _ = http.Get(url) }()
	started.Wait()

	cancel()
	require.ErrorIs(t, receive(t, result, runStillRunning), context.DeadlineExceeded)
}

func TestRunReturnsServeError(t *testing.T) {
	listener, _ := listen(t)
	require.NoError(t, listener.Close())

	cancel, result := run(listener, nil)
	t.Cleanup(cancel)

	require.ErrorIs(t, receive(t, result, "run did not return the serve error"), net.ErrClosed)
}
