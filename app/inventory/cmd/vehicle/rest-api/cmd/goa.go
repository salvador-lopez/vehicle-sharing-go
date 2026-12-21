package cmd

import (
	"context"
	"net/http"

	"github.com/spf13/cobra"

	"vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/goa"
)

var goaCmd = &cobra.Command{
	Use:   "goa",
	Short: "Serve the API generated from the goa design",
	RunE: func(cmd *cobra.Command, args []string) error {
		return serve("goa", func(_ context.Context, d dependencies) http.Handler {
			return goa.NewHandler(d.carQueryService, d.createCarHandler, d.logger, debug)
		})
	},
}

func init() {
	addDebugFlag(goaCmd)
	rootCmd.AddCommand(goaCmd)
}
