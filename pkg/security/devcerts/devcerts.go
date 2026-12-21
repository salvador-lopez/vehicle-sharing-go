package devcerts

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"vehicle-sharing-go/pkg/security/pki"
)

const (
	CAFile         = "ca.crt"
	ServerCertFile = "server.crt"
	ServerKeyFile  = "server.key"
)

const (
	rootCommonName         = "Vehicle Sharing Dev Root CA"
	intermediateCommonName = "Vehicle Sharing Dev Intermediate CA"

	day                  = 24 * time.Hour
	rootValidity         = 365 * day
	intermediateValidity = 180 * day
	serverValidity       = 90 * day
)

func Write(outDir, commonName string, dnsNames []string) error {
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
	key, err := pki.EncodePrivateKeyPEM(server.Signer)
	if err != nil {
		return fmt.Errorf("encoding server key: %w", err)
	}

	files := []struct {
		name string
		data []byte
		perm os.FileMode
	}{
		{CAFile, pki.EncodeCertificatesPEM(root.Certificate), 0o644},
		{ServerCertFile, pki.EncodeCertificatesPEM(server.Certificate, intermediate.Certificate), 0o644},
		{ServerKeyFile, key, 0o600},
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(outDir, f.name), f.data, f.perm); err != nil {
			return fmt.Errorf("writing %s: %w", f.name, err)
		}
	}
	return nil
}
