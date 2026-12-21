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

	"github.com/google/uuid"
	gormdb "gorm.io/gorm"

	"vehicle-sharing-go/app/inventory/internal/vehicle/command"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm/model"
	gormpkg "vehicle-sharing-go/pkg/database/gorm"
	modelpkg "vehicle-sharing-go/pkg/database/gorm/model"
	commandpkg "vehicle-sharing-go/pkg/domain/event"
	"vehicle-sharing-go/pkg/httpserver"
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

const defaultAddr = "http://localhost:8088/api/inventory/vehicles"

const (
	readHeaderTimeout = time.Minute
	shutdownTimeout   = 5 * time.Second
)

// dependencies holds everything a server library needs to build the API handler.
type dependencies struct {
	url              *url.URL
	carQueryService  *gorm.CarProjectionRepository
	createCarHandler *command.CreateCarHandler
	logger           *log.Logger
}

// serve builds the dependencies and the handler of the given library, then serves it
// until SIGINT/SIGTERM (graceful shutdown) or a server error.
func serve(library string, newHandler func(ctx context.Context, d dependencies) http.Handler) error {
	logger := log.New(os.Stderr, fmt.Sprintf("[inventory-vehicles-rest-api-%s] ", library), log.Ltime)

	if host != "localhost" {
		return fmt.Errorf("invalid host argument: %q (valid hosts: localhost)", host)
	}

	// With --secure, missing or invalid certificate files stop the service: never fall back to plain HTTP.
	var tlsConfig *tls.Config
	if secure {
		var err error
		tlsConfig, err = tlsconfig.NewServer(tlsCert, tlsKey)
		if err != nil {
			return fmt.Errorf("loading TLS config: %w", err)
		}
	}

	u, err := serverURL()
	if err != nil {
		return err
	}

	dsnConfig := gormpkg.DSNConfig{
		UserName:     dbUser,
		Password:     dbPassword,
		DatabaseName: dbName,
		Host:         dbHost,
		Port:         dbPort,
	}
	dbConn, err := gormpkg.NewConnectionFromConfig(&gormpkg.Config{LogQueries: dbDebug}, dsnConfig, &gormdb.Config{})
	if err != nil {
		return fmt.Errorf("creating db connection: %w", err)
	}

	carRepo := gorm.NewCarRepository(dbConn)
	if err := dbConn.Db().AutoMigrate(&model.Car{}); err != nil {
		return fmt.Errorf("auto-migrating car model: %w", err)
	}

	outboxRepo := gormpkg.NewOutboxRepository(dbConn)
	if err := dbConn.Db().AutoMigrate(&modelpkg.OutboxRecord{}); err != nil {
		return fmt.Errorf("auto-migrating outbox model: %w", err)
	}
	aggRootEventPublisher := commandpkg.NewAgRootEventPublisher(outboxRepo)

	carQueryService := gorm.NewCarProjectionRepository(dbConn.Db())
	createCarHandler := command.NewCreateCarHandler(uuid.New, time.Now, carRepo, dbConn, aggRootEventPublisher)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	listener, err := net.Listen("tcp", u.Host)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", u.Host, err)
	}

	server := &http.Server{
		Handler: newHandler(ctx, dependencies{
			url:              u,
			carQueryService:  carQueryService,
			createCarHandler: createCarHandler,
			logger:           logger,
		}),
		TLSConfig:         tlsConfig,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	logger.Printf("%s listening on %s", library, u)
	if err := httpserver.Run(ctx, server, listener, shutdownTimeout); err != nil {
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
