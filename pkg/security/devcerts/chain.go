package devcerts

import (
	"fmt"
	"time"

	"vehicle-sharing-go/pkg/security/pki"
)

const (
	rootCommonName         = "Vehicle Sharing Dev Root CA"
	intermediateCommonName = "Vehicle Sharing Dev Intermediate CA"

	day                  = 24 * time.Hour
	rootValidity         = 365 * day
	intermediateValidity = 180 * day
	serverValidity       = 90 * day
)

// WriteChain issues a root CA, an intermediate CA and a server certificate for dnsNames,
// and writes the root as the certificate clients trust and the server certificate with
// its intermediate. The CA keys are discarded.
func WriteChain(outDir, commonName string, dnsNames []string) error {
	root, err := pki.NewRootCA(rootCommonName, rootValidity)
	if err != nil {
		return fmt.Errorf("issuing root CA: %w", err)
	}
	intermediate, err := root.NewIntermediateCA(intermediateCommonName, intermediateValidity)
	if err != nil {
		return fmt.Errorf("issuing intermediate CA: %w", err)
	}
	server, err := intermediate.NewServerCert(commonName, dnsNames, serverValidity)
	if err != nil {
		return fmt.Errorf("issuing server certificate: %w", err)
	}
	return writeFiles(outDir, root.Certificate, server, intermediate.Certificate)
}
