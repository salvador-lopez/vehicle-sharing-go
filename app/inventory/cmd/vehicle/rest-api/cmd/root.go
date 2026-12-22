package cmd

import (
	"os"
	"time"

	"github.com/spf13/cobra"
)

var (
	host     string
	domain   string
	httpPort string

	dbUser     string
	dbPassword string
	dbName     string
	dbHost     string
	dbPort     int
	dbDebug    bool

	secure  bool
	tlsCert string
	tlsKey  string

	hstsMaxAge time.Duration

	debug bool
)

var rootCmd = &cobra.Command{
	Use:          "inventory-vehicles-rest-api",
	Short:        "Serve the inventory vehicles REST API with the chosen server library.",
	SilenceUsage: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	flags := rootCmd.PersistentFlags()
	flags.StringVar(&host, "host", "localhost", "server host (valid values: localhost)")
	flags.StringVar(&domain, "domain", "", "host domain name (overrides the default host)")
	flags.StringVar(&httpPort, "http-port", "", "HTTP port (overrides the default port)")

	flags.StringVar(&dbUser, "db-user", "inventory", "database user")
	flags.StringVar(&dbPassword, "db-password", "inventory", "database password")
	flags.StringVar(&dbName, "db-name", "inventory", "database name")
	flags.StringVar(&dbHost, "db-host", "localhost", "database host")
	flags.IntVar(&dbPort, "db-port", 3308, "database port")
	flags.BoolVar(&dbDebug, "db-debug", false, "database debug mode")

	flags.BoolVar(&secure, "secure", false, "serve HTTPS")
	flags.StringVar(&tlsCert, "tls-cert", "certs/server.crt", "PEM server certificate chain (leaf first) used with --secure")
	flags.StringVar(&tlsKey, "tls-key", "certs/server.key", "PEM server private key used with --secure")
	flags.DurationVar(&hstsMaxAge, "hsts-max-age", 5*time.Minute, "HSTS max-age sent over HTTPS; it applies to every port of the host, so keep it short on localhost (production: e.g. 8760h)")
}

func addDebugFlag(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&debug, "debug", false, "log request and response bodies")
}
