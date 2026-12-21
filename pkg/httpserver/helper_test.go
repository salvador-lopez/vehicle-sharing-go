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
	runStopTimeout  = time.Second
	shutdownTimeout = 10 * time.Millisecond
)

// run starts httpserver.Run with handler on a free local port and returns its URL,
// a function that cancels its context and the channel that receives its result.
func run(t *testing.T, handler http.Handler) (string, context.CancelFunc, <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { result <- httpserver.Run(ctx, &http.Server{Handler: handler}, listener, shutdownTimeout) }()
	return "http://" + listener.Addr().String(), cancel, result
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
