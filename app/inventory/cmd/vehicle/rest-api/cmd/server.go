package cmd

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"sync"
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
	"vehicle-sharing-go/pkg/security/tlsconfig"
)

const defaultAddr = "http://localhost:8088/api/inventory/vehicles"

// server holds everything a server library needs to start serving the API.
type server struct {
	ctx              context.Context
	shutdownHook     shutdownHookFunc
	url              *url.URL
	tlsConfig        *tls.Config
	carQueryService  *gorm.CarProjectionRepository
	createCarHandler *command.CreateCarHandler
	wg               *sync.WaitGroup
	errc             chan error
	logger           *log.Logger
}

// serve builds the dependencies, starts the server with the given library and blocks until a signal or server error.
func serve(library string, start func(s server)) error {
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

	// Used by both the signal handler and the server goroutines to stop the main goroutine.
	errc := make(chan error)
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errc <- fmt.Errorf("%s", <-c)
	}()

	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())

	start(server{
		ctx:              ctx,
		shutdownHook:     registerShutdownHook(ctx, logger),
		url:              u,
		tlsConfig:        tlsConfig,
		carQueryService:  carQueryService,
		createCarHandler: createCarHandler,
		wg:               &wg,
		errc:             errc,
		logger:           logger,
	})

	logger.Printf("exiting (%v)", <-errc)
	cancel()
	wg.Wait()
	logger.Println("exited")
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
