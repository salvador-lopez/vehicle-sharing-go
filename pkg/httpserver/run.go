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
	go server.Serve(listener)
	return ShutdownOnDone(ctx, server, timeout)
}
