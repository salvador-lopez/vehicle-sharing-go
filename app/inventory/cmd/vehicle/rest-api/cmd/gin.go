package cmd

import (
	"context"
	"net/http"

	"github.com/spf13/cobra"

	"vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/gin"
)

var ginCmd = &cobra.Command{
	Use:   "gin",
	Short: "Serve the API with the gin framework",
	RunE: func(cmd *cobra.Command, args []string) error {
		return serve("gin", func(_ context.Context, d dependencies) http.Handler {
			return gin.NewHandler(d.url, d.CarQueryService, d.CreateCarHandler, debug)
		})
	},
}

func init() {
	addDebugFlag(ginCmd)
	rootCmd.AddCommand(ginCmd)
}
