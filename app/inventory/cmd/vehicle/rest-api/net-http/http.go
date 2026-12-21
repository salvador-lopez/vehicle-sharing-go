package nethttp

import (
	"context"
	"log"
	"net/http"

	"vehicle-sharing-go/app/inventory/internal/vehicle/command"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm"
	"vehicle-sharing-go/app/inventory/internal/vehicle/handler/net-http/rest"
)

// NewHandler returns the API routes served with the standard library mux.
func NewHandler(
	ctx context.Context,
	carQueryService *gorm.CarProjectionRepository,
	createCarCommandHandler *command.CreateCarHandler,
	logger *log.Logger,
) http.Handler {
	mux := http.NewServeMux()
	carHandler := rest.NewCarHandler(createCarCommandHandler, carQueryService)
	registerHandlers(ctx, mux, carHandler, logger)
	return mux
}
