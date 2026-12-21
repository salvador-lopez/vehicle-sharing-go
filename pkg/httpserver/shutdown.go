package httpserver

import (
	"context"
	"net/http"
	"time"
)

// ShutdownOnDone blocks until ctx is done and then gracefully shuts the server down,
// waiting at most timeout for in-flight requests to finish.
func ShutdownOnDone(ctx context.Context, server *http.Server, timeout time.Duration) error {
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
