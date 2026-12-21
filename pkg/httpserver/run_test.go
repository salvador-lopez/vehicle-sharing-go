//go:build unit

package httpserver_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"vehicle-sharing-go/pkg/httpserver"
)

func TestRun(t *testing.T) {
	listener, url := listen(t)
	client := &http.Client{Timeout: serveStopTimeout}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})}
	ctx, cancel := context.WithCancel(context.Background())
	run := make(chan error, 1)
	go func() { run <- httpserver.Run(ctx, server, listener, shutdownTimeout) }()

	resp, err := client.Get(url)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	cancel()
	require.NoError(t, receive(t, run, "run still running after context cancellation"))
	_, err = client.Get(url)
	require.Error(t, err)
}
