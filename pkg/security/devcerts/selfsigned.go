package devcerts

import (
	"fmt"

	"vehicle-sharing-go/pkg/security/pki"
)

// WriteSelfSigned issues a self-signed server certificate for dnsNames and writes it both
// as the server certificate and as the certificate clients trust (pinning).
func WriteSelfSigned(outDir, commonName string, dnsNames []string) error {
	server, err := pki.NewSelfSignedServerCert(commonName, dnsNames, serverValidity)
	if err != nil {
		return fmt.Errorf("issuing self-signed server certificate: %w", err)
	}
	return writeFiles(outDir, server.Certificate, server)
}
