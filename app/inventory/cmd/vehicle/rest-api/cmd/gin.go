package cmd

import (
	"github.com/spf13/cobra"

	"vehicle-sharing-go/app/inventory/cmd/vehicle/rest-api/gin"
)

var ginCmd = &cobra.Command{
	Use:   "gin",
	Short: "Serve the API with the gin framework",
	RunE: func(cmd *cobra.Command, args []string) error {
		return serve("gin", func(s server) {
			gin.HandleHTTPServer(s.shutdownHook, s.url, s.carQueryService, s.createCarHandler, s.wg, s.errc, s.logger, debug)
		})
	},
}

func init() {
	addDebugFlag(ginCmd)
	rootCmd.AddCommand(ginCmd)
}
