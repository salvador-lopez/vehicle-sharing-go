package cmd

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/bootstrap"
	gormpkg "vehicle-sharing-go/pkg/database/gorm"
	"vehicle-sharing-go/pkg/http/middleware"
	"vehicle-sharing-go/pkg/http/server"
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

const defaultAddr = "http://localhost:8088/api/inventory/vehicles"

const (
	readHeaderTimeout = time.Minute
	shutdownTimeout   = 5 * time.Second
)

// dependencies holds everything a server library needs to build the API handler.
type dependencies struct {
	*bootstrap.Dependencies
	url    *url.URL
	logger *log.Logger
}

// serve builds the dependencies and the handler of the given library, then serves it
// until SIGINT/SIGTERM (graceful shutdown) or a server error. With --secure, SIGHUP
// reloads the TLS certificate and key files.
func serve(library string, newHandler func(ctx context.Context, d dependencies) http.Handler) error {
	logger := log.New(os.Stderr, fmt.Sprintf("[inventory-vehicles-rest-api-%s] ", library), log.Ltime)

	if host != "localhost" {
		return fmt.Errorf("invalid host argument: %q (valid hosts: localhost)", host)
	}

	// With --secure, missing or invalid certificate files stop the service: never fall back to plain HTTP.
	var tlsServer *tlsconfig.Server
	var tlsConfig *tls.Config
	if secure {
		var err error
		tlsServer, err = tlsconfig.NewServer(tlsCert, tlsKey)
		if err != nil {
			return fmt.Errorf("loading TLS config: %w", err)
		}
		tlsConfig = tlsServer.Config()
	}

	u, err := serverURL()
	if err != nil {
		return err
	}

	deps, err := bootstrap.New(bootstrap.Config{
		DSN: gormpkg.DSNConfig{
			UserName:     dbUser,
			Password:     dbPassword,
			DatabaseName: dbName,
			Host:         dbHost,
			Port:         dbPort,
		},
		LogQueries: dbDebug,
	})
	if err != nil {
		return fmt.Errorf("bootstrapping dependencies: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if tlsServer != nil {
		reload := make(chan os.Signal, 1)
		signal.Notify(reload, syscall.SIGHUP)
		defer signal.Stop(reload)
		go tlsServer.ReloadOn(ctx, reload, func(err error) {
			if err != nil {
				logger.Printf("keeping the current TLS certificate: %v", err)
				return
			}
			logger.Println("reloaded TLS certificate")
		})
	}

	listener, err := net.Listen("tcp", u.Host)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", u.Host, err)
	}

	srv := &http.Server{
		Handler:           middleware.HSTS(newHandler(ctx, dependencies{Dependencies: deps, url: u, logger: logger}), hstsMaxAge),
		TLSConfig:         tlsConfig,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	logger.Printf("%s listening on %s", library, u)
	if err := server.Run(ctx, srv, listener, shutdownTimeout); err != nil {
		return fmt.Errorf("serving %s: %w", library, err)
	}
	logger.Println("shut down gracefully")
	return nil
}

func serverURL() (*url.URL, error) {
	u, err := url.Parse(defaultAddr)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", defaultAddr, err)
	}
	if secure {
		u.Scheme = "https"
	}
	if domain != "" {
		u.Host = domain
	}
	if httpPort != "" {
		h, _, err := net.SplitHostPort(u.Host)
		if err != nil {
			return nil, fmt.Errorf("invalid URL host %q: %w", u.Host, err)
		}
		u.Host = net.JoinHostPort(h, httpPort)
	} else if u.Port() == "" {
		u.Host = net.JoinHostPort(u.Host, "80")
	}
	return u, nil
}
