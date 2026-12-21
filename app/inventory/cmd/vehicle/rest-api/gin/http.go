package gin

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"vehicle-sharing-go/app/inventory/internal/vehicle/command"
	"vehicle-sharing-go/app/inventory/internal/vehicle/database/gorm"
	"vehicle-sharing-go/app/inventory/internal/vehicle/handler/gin/rest"
)

// NewHandler returns the API routes served with the gin framework.
func NewHandler(
	addr *url.URL,
	carQueryService *gorm.CarProjectionRepository,
	createCarCommandHandler *command.CreateCarHandler,
	debug bool,
) http.Handler {
	if debug {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.Default()

	carHandler := rest.NewCarHandler(createCarCommandHandler, carQueryService)
	registerHandlers(r, addr, carHandler)
	return r
}
