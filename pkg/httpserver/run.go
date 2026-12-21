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
	serve := func() error { return server.Serve(listener) }
	if server.TLSConfig != nil {
		// Empty file names: the certificate is already in server.TLSConfig.
		serve = func() error { return server.ServeTLS(listener, "", "") }
	}
	go func() { served <- serve() }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
