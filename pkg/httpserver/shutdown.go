package httpserver

import (
	"context"
	"net/http"
)

// ShutdownOnDone blocks until ctx is done and then gracefully shuts the server down.
func ShutdownOnDone(ctx context.Context, server *http.Server) error {
	<-ctx.Done()
	return server.Shutdown(context.Background())
}
