//go:build unit

package httpserver_test

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

const runStillRunning = "run still running after context cancellation"

func TestRun(t *testing.T) {
	client := &http.Client{Timeout: runStopTimeout}
	url, cancel, result := run(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
	url, cancel, result := run(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		started.Done()
		release.Wait()
	}))
	go func() { _, _ = http.Get(url) }()
	started.Wait()

	cancel()
	require.ErrorIs(t, receive(t, result, runStillRunning), context.DeadlineExceeded)
}
