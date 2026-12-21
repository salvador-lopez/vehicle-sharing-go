//go:build unit

package httpserver_test

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

const runStillRunning = "run still running after context cancellation"

func TestRun(t *testing.T) {
	plainHTTP := func(*testing.T) (server, client *tls.Config) { return nil, nil }
	tests := []struct {
		name       string
		scheme     string
		tlsConfigs func(t *testing.T) (server, client *tls.Config)
	}{
		{
			name:       "plain HTTP",
			scheme:     "http",
			tlsConfigs: plainHTTP,
		},
		{
			name:       "TLS",
			scheme:     "https",
			tlsConfigs: tlsConfigs,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			serverTLS, clientTLS := tt.tlsConfigs(t)
			client := newClient(clientTLS)
			listener, addr := listen(t)
			url := tt.scheme + "://" + addr
			cancel, result := run(listener, &http.Server{Handler: noContent, TLSConfig: serverTLS})

			requireNoContent(t, client, url)

			cancel()
			require.NoError(t, receive(t, result, runStillRunning))
			_, err := client.Get(url)
			require.Error(t, err)
		})
	}
}

func TestRunShutdownTimesOutWithInFlightRequest(t *testing.T) {
	var started, release sync.WaitGroup
	started.Add(1)
	release.Add(1)
	t.Cleanup(release.Done)
	listener, addr := listen(t)
	cancel, result := run(listener, &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		started.Done()
		release.Wait()
	})})
	go func() { _, _ = http.Get("http://" + addr) }()
	started.Wait()

	cancel()
	require.ErrorIs(t, receive(t, result, runStillRunning), context.DeadlineExceeded)
}

func TestRunReturnsServeError(t *testing.T) {
	listener, _ := listen(t)
	require.NoError(t, listener.Close())

	cancel, result := run(listener, &http.Server{})
	t.Cleanup(cancel)

	require.ErrorIs(t, receive(t, result, "run did not return the serve error"), net.ErrClosed)
}
