package cmd

import (
	"context"
	"net/http"

	"github.com/spf13/cobra"

	nethttp "vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/net-http"
)

var netHTTPCmd = &cobra.Command{
	Use:   "net-http",
	Short: "Serve the API with the standard library net/http server",
	RunE: func(cmd *cobra.Command, args []string) error {
		return serve("net-http", func(ctx context.Context, d dependencies) http.Handler {
			return nethttp.NewHandler(ctx, d.CarQueryService, d.CreateCarHandler, d.logger)
		})
	},
}

func init() {
	rootCmd.AddCommand(netHTTPCmd)
}
