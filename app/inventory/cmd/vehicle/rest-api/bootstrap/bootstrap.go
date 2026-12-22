// Package bootstrap builds the rest-api dependencies (composition root).
package bootstrap

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	gormdb "gorm.io/gorm"

	"vehicle-sharing-go/app/inventory/internal/vehicle/command"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm/model"
	gormpkg "vehicle-sharing-go/pkg/database/gorm"
	modelpkg "vehicle-sharing-go/pkg/database/gorm/model"
	"vehicle-sharing-go/pkg/domain/event"
)

// Config holds what New needs to build the dependencies.
type Config struct {
	DSN        gormpkg.DSNConfig
	LogQueries bool
}

// Dependencies holds what the rest-api handlers need.
type Dependencies struct {
	CreateCarHandler *command.CreateCarHandler
	CarQueryService  *gorm.CarProjectionRepository
}

// New connects to the database, migrates the write models and wires the rest-api dependencies.
func New(cfg Config) (*Dependencies, error) {
	dbConn, err := gormpkg.NewConnectionFromConfig(&gormpkg.Config{LogQueries: cfg.LogQueries}, cfg.DSN, &gormdb.Config{})
	if err != nil {
		return nil, fmt.Errorf("creating db connection: %w", err)
	}
	if err := dbConn.Db().AutoMigrate(&model.Car{}, &modelpkg.OutboxRecord{}); err != nil {
		return nil, fmt.Errorf("auto-migrating models: %w", err)
	}
	carRepo := gorm.NewCarRepository(dbConn)
	evtPublisher := event.NewAgRootEventPublisher(gormpkg.NewOutboxRepository(dbConn))
	return &Dependencies{
		CreateCarHandler: command.NewCreateCarHandler(uuid.New, time.Now, carRepo, dbConn, evtPublisher),
		CarQueryService:  gorm.NewCarProjectionRepository(dbConn.Db()),
	}, nil
}
