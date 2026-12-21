package nethttp

import (
	"context"
	"crypto/tls"
	"errors"
	"log"
	"net/http"
	"net/url"
	"sync"
	"vehicle-sharing-go/app/inventory/internal/vehicle/command"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm"
	"vehicle-sharing-go/app/inventory/internal/vehicle/handler/net-http/rest"
)

func HandleHTTPServer(
	ctx context.Context,
	shutdownHook func(server *http.Server, name string),
	addr *url.URL,
	tlsConfig *tls.Config,
	carQueryService *gorm.CarProjectionRepository,
	createCarCommandHandler *command.CreateCarHandler,
	wg *sync.WaitGroup,
	errc chan<- error,
	logger *log.Logger,
) {
	mux := http.NewServeMux()

	carHandler := rest.NewCarHandler(createCarCommandHandler, carQueryService)
	registerHandlers(ctx, mux, carHandler, logger)

	server := &http.Server{
		Addr:      addr.Host,
		Handler:   mux,
		TLSConfig: tlsConfig,
	}

	listen := server.ListenAndServe
	if tlsConfig != nil {
		// Empty file names: the certificate is already in server.TLSConfig.
		listen = func() error { return server.ListenAndServeTLS("", "") }
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		logger.Printf("http-net listening on %s", addr)
		if err := listen(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
	}()

	shutdownHook(server, "net-http")
}
