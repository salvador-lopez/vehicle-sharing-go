package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"vehicle-sharing-go/pkg/security/devcerts"
)

var (
	outDir     string
	commonName string
	dnsNames   string
	selfSigned bool
)

var rootCmd = &cobra.Command{
	Use:          "inventory-devcerts",
	Short:        "Write development TLS certificates for the inventory services: a CA chain, or a self-signed certificate to pin.",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if selfSigned {
			return devcerts.WriteSelfSigned(outDir, commonName, devcerts.ParseDNSNames(dnsNames))
		}
		return devcerts.WriteChain(outDir, commonName, devcerts.ParseDNSNames(dnsNames))
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVar(&outDir, "out", "certs", "existing directory where the certificate files are written")
	rootCmd.Flags().StringVar(&commonName, "cn", "", "server certificate common name")
	rootCmd.Flags().StringVar(&dnsNames, "dns", "", "comma-separated server certificate DNS names")
	rootCmd.Flags().BoolVar(&selfSigned, "self-signed", false, "write a self-signed server certificate, also as ca.crt for clients to pin, instead of a CA chain")
}
