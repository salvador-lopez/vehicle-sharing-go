package cmd

import (
	"github.com/spf13/cobra"

	"vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/goa"
)

var goaCmd = &cobra.Command{
	Use:   "goa",
	Short: "Serve the API generated from the goa design",
	RunE: func(cmd *cobra.Command, args []string) error {
		return serve("goa", func(s server) {
			goa.HandleHTTPServer(s.ctx, s.url, s.carQueryService, s.createCarHandler, s.wg, s.errc, s.logger, debug)
		})
	},
}

func init() {
	addDebugFlag(goaCmd)
	rootCmd.AddCommand(goaCmd)
}
