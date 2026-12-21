package cmd

import (
	"github.com/spf13/cobra"

	nethttp "vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/net-http"
)

var netHTTPCmd = &cobra.Command{
	Use:   "net-http",
	Short: "Serve the API with the standard library net/http server",
	RunE: func(cmd *cobra.Command, args []string) error {
		return serve("net-http", func(s server) {
			nethttp.HandleHTTPServer(s.ctx, s.shutdownHook, s.url, s.tlsConfig, s.carQueryService, s.createCarHandler, s.wg, s.errc, s.logger)
		})
	},
}

func init() {
	rootCmd.AddCommand(netHTTPCmd)
}
