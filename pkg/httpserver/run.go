package httpserver

import (
	"context"
	"net"
	"net/http"
	"time"
)

// Run serves on listener until ctx is done and then gracefully shuts the server down,
// waiting at most timeout for in-flight requests to finish.
func Run(ctx context.Context, server *http.Server, listener net.Listener, timeout time.Duration) error {
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
